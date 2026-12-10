-- Hạ tầng dùng chung cho mọi bảng: extension, hàm trigger chặn xoá, tự cập nhật updated_at, ghi nhật ký.

-- +goose Up

-- Tìm kiếm không dấu ("mi tom" tìm ra "Mì tôm") và tìm gần đúng (trigram).
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- unaccent() mặc định không phải IMMUTABLE nên không dùng được trong index => bọc lại.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION immutable_unaccent(text)
RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT
AS $$ SELECT public.unaccent('public.unaccent'::regdictionary, $1) $$;
-- +goose StatementEnd

-- Người đang thao tác, do backend gán trong mỗi transaction: set_config('app.user_id', '<id>', true).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION app_current_user_id()
RETURNS bigint
LANGUAGE sql STABLE
AS $$ SELECT NULLIF(current_setting('app.user_id', true), '')::bigint $$;
-- +goose StatementEnd

-- QUY TẮC 1: chặn mọi lệnh DELETE / TRUNCATE (kể cả khi chạy bằng tài khoản quản trị DB).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_hard_delete()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'Không được xoá cứng dữ liệu bảng "%" (%). Hệ thống chỉ cho phép xoá mềm.', TG_TABLE_NAME, TG_OP
        USING ERRCODE = 'restrict_violation',
              HINT = 'Dùng is_deleted = true (xoá mềm), is_active = false (ẩn) hoặc status (phiếu).';
END;
$$;
-- +goose StatementEnd

-- Tự cập nhật updated_at (và updated_by nếu bảng có cột này và đã gán app.user_id).
-- jsonb_populate_record bỏ qua khoá không tồn tại => dùng chung được cho mọi bảng.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    NEW := jsonb_populate_record(NEW, jsonb_strip_nulls(jsonb_build_object(
        'updated_at', now(),
        'updated_by', app_current_user_id()
    )));
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Bảng nhật ký: chỉ INSERT (user ứng dụng bị REVOKE UPDATE, DELETE bị trigger chặn).
CREATE TABLE audit_logs (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at    timestamptz  NOT NULL DEFAULT now(),
    user_id        bigint,
    username       varchar(50),
    action         varchar(30)  NOT NULL,
    entity_type    varchar(50),
    entity_id      bigint,
    old_data       jsonb,
    new_data       jsonb,
    changed_fields text[],
    description    varchar(500),
    ip_address     inet,
    user_agent     varchar(500)
);
CREATE INDEX idx_audit_logs_occurred_at ON audit_logs (occurred_at);
CREATE INDEX idx_audit_logs_entity      ON audit_logs (entity_type, entity_id);
CREATE INDEX idx_audit_logs_user        ON audit_logs (user_id, occurred_at);
CREATE INDEX idx_audit_logs_action      ON audit_logs (action);
COMMENT ON TABLE audit_logs IS 'Nhật ký mọi thao tác. Chỉ INSERT, không UPDATE/DELETE.';

-- QUY TẮC 6: trigger ghi nhật ký dùng chung. Gắn AFTER INSERT OR UPDATE vào từng bảng.
-- Cột nhạy cảm (mật khẩu băm, token) bị loại khỏi old_data/new_data, chỉ ghi TÊN cột trong changed_fields.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION audit_row_change()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    c_hidden   CONSTANT text[] := ARRAY['password_hash', 'refresh_token_hash'];
    v_uid      bigint := app_current_user_id();
    v_username varchar(50);
    v_old      jsonb;
    v_new      jsonb;
    v_changed  text[];
BEGIN
    IF TG_OP = 'INSERT' THEN
        v_new := to_jsonb(NEW);
    ELSE -- UPDATE
        v_old := to_jsonb(OLD);
        v_new := to_jsonb(NEW);
        SELECT array_agg(n.key ORDER BY n.key) INTO v_changed
        FROM jsonb_each(v_new) AS n
        WHERE n.value IS DISTINCT FROM v_old -> n.key
          AND n.key NOT IN ('updated_at', 'updated_by');
        IF v_changed IS NULL THEN
            RETURN NULL; -- không có thay đổi thực sự => không ghi log
        END IF;
    END IF;

    IF v_uid IS NOT NULL THEN
        SELECT u.username INTO v_username FROM users u WHERE u.id = v_uid;
    END IF;

    INSERT INTO audit_logs (user_id, username, action, entity_type, entity_id,
                            old_data, new_data, changed_fields, ip_address)
    VALUES (v_uid, v_username, TG_OP, TG_TABLE_NAME, (v_new ->> 'id')::bigint,
            v_old - c_hidden, v_new - c_hidden, v_changed,
            NULLIF(current_setting('app.ip', true), '')::inet);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- Gắn bộ trigger chuẩn cho 1 bảng (gọi trong migration mỗi khi tạo bảng mới):
--   chặn DELETE + TRUNCATE, [tự cập nhật updated_at], [ghi audit_logs].
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION attach_standard_triggers(
    p_table      regclass,
    p_audit      boolean DEFAULT true,
    p_updated_at boolean DEFAULT true)
RETURNS void
LANGUAGE plpgsql
AS $$
DECLARE
    v_name text := (SELECT relname FROM pg_class WHERE oid = p_table);
BEGIN
    EXECUTE format('CREATE TRIGGER %I BEFORE DELETE ON %s FOR EACH ROW EXECUTE FUNCTION prevent_hard_delete()',
                   'trg_' || v_name || '_no_delete', p_table);
    EXECUTE format('CREATE TRIGGER %I BEFORE TRUNCATE ON %s FOR EACH STATEMENT EXECUTE FUNCTION prevent_hard_delete()',
                   'trg_' || v_name || '_no_truncate', p_table);
    IF p_updated_at THEN
        EXECUTE format('CREATE TRIGGER %I BEFORE UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION set_updated_at()',
                       'trg_' || v_name || '_updated_at', p_table);
    END IF;
    IF p_audit THEN
        EXECUTE format('CREATE TRIGGER %I AFTER INSERT OR UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION audit_row_change()',
                       'trg_' || v_name || '_audit', p_table);
    END IF;
END;
$$;
-- +goose StatementEnd
REVOKE EXECUTE ON FUNCTION attach_standard_triggers(regclass, boolean, boolean) FROM PUBLIC;

-- audit_logs: chỉ chặn xoá, không tự ghi log chính nó.
SELECT attach_standard_triggers('audit_logs', p_audit => false, p_updated_at => false);

-- +goose Down
-- Cố ý để trống: hệ thống không DROP dữ liệu. Muốn thay đổi thì viết migration mới.
