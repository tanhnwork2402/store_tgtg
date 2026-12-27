import { ChevronRight } from 'lucide-react'
import { NavLink, useLocation } from 'react-router'

import { BrandLogo } from '@/components/common/BrandLogo'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  SidebarRail,
} from '@/components/ui/sidebar'

import { BRAND } from '@/lib/brand'

import { type NavItem, type NavLeaf } from './nav'
import { useNav } from './useNav'

function SoonBadge() {
  return (
    <span className="ml-auto rounded bg-sidebar-accent px-1.5 py-0.5 text-[10px] font-medium text-sidebar-foreground/70 group-data-[collapsible=icon]:hidden">
      Sắp có
    </span>
  )
}

function LeafLink({ leaf }: { leaf: NavLeaf }) {
  const { pathname } = useLocation()
  if (leaf.soon) {
    return (
      <SidebarMenuSubButton aria-disabled className="cursor-not-allowed opacity-55">
        <span>{leaf.title}</span>
        <SoonBadge />
      </SidebarMenuSubButton>
    )
  }
  return (
    <SidebarMenuSubButton asChild isActive={pathname === leaf.to}>
      <NavLink to={leaf.to}>{leaf.title}</NavLink>
    </SidebarMenuSubButton>
  )
}

function MenuItem({ item }: { item: NavItem }) {
  const { pathname } = useLocation()

  if (!item.children) {
    return (
      <SidebarMenuItem>
        <SidebarMenuButton asChild tooltip={item.title} isActive={pathname === item.to}>
          <NavLink to={item.to ?? '/'} end>
            <item.icon />
            <span>{item.title}</span>
          </NavLink>
        </SidebarMenuButton>
      </SidebarMenuItem>
    )
  }

  const hasActive = item.children.some((c) => c.to === pathname)
  const allSoon = item.children.every((c) => c.soon)
  return (
    <Collapsible asChild defaultOpen={hasActive} className="group/collapsible">
      <SidebarMenuItem>
        <CollapsibleTrigger asChild>
          <SidebarMenuButton tooltip={item.title} isActive={hasActive} className={allSoon ? 'opacity-75' : undefined}>
            <item.icon />
            <span>{item.title}</span>
            <ChevronRight className="ml-auto transition-transform duration-200 group-data-[state=open]/collapsible:rotate-90" />
          </SidebarMenuButton>
        </CollapsibleTrigger>
        <CollapsibleContent>
          <SidebarMenuSub>
            {item.children.map((leaf) => (
              <SidebarMenuSubItem key={leaf.to}>
                <LeafLink leaf={leaf} />
              </SidebarMenuSubItem>
            ))}
          </SidebarMenuSub>
        </CollapsibleContent>
      </SidebarMenuItem>
    </Collapsible>
  )
}

/** Menu bên trái: thu gọn thành cột icon (nút trên thanh trên hoặc Ctrl+B), trên điện thoại thành ngăn kéo. */
export function AppSidebar() {
  const { nav } = useNav()
  return (
    <Sidebar collapsible="icon">
      <SidebarHeader className="h-14 justify-center border-b border-sidebar-border">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" asChild className="hover:bg-transparent active:bg-transparent">
              <NavLink to="/">
                <BrandLogo className="size-9 shrink-0 group-data-[collapsible=icon]:size-8" />
                <div className="grid flex-1 text-left leading-tight">
                  <span className="truncate text-[11px] tracking-wide text-sidebar-foreground/70 uppercase">
                    {BRAND.parentUnit}
                  </span>
                  <span className="truncate font-semibold text-white uppercase">{BRAND.unitName}</span>
                </div>
              </NavLink>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        {nav.map((section, i) => (
          <SidebarGroup key={section.label ?? i}>
            {section.label && (
              <SidebarGroupLabel className="text-[11px] uppercase tracking-wider text-sidebar-foreground/50">
                {section.label}
              </SidebarGroupLabel>
            )}
            <SidebarMenu>
              {section.items.map((item) => (
                <MenuItem key={item.title} item={item} />
              ))}
            </SidebarMenu>
          </SidebarGroup>
        ))}
      </SidebarContent>

      <SidebarFooter className="border-t border-sidebar-border px-4 py-3 text-[11px] text-sidebar-foreground/50 group-data-[collapsible=icon]:hidden">
        {BRAND.appName}
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
