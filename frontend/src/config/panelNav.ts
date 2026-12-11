import {
    TbHome, TbUsers, TbShieldLock, TbKey, TbUserShield, TbWallet,
    TbLayoutDashboard, TbReceipt, TbChartPie, TbTarget, TbRepeat
} from 'react-icons/tb'
import type { ComponentType, SVGProps } from 'react'

export type NavIcon = ComponentType<SVGProps<SVGSVGElement>>

export interface NavSub { name: string; href: string; icon: NavIcon; permission: string }
export interface NavItem { name: string; href?: string; icon: NavIcon; permission?: string; subItems?: NavSub[] }

/** Single source of truth for the panel sidebar and the top pill navigation. */
export const PANEL_NAV: NavItem[] = [
    { name: 'Dashboard', href: '/panel/dashboard', icon: TbHome, permission: 'view_dashboard' },
    {
        name: 'Personal Finance', icon: TbWallet, permission: 'view_dashboard',
        subItems: [
            { name: 'Overview', href: '/panel/finance/overview', icon: TbLayoutDashboard, permission: 'view_dashboard' },
            { name: 'Transactions', href: '/panel/finance/transactions', icon: TbReceipt, permission: 'view_dashboard' },
            { name: 'Budgets', href: '/panel/finance/budgets', icon: TbChartPie, permission: 'view_dashboard' },
            { name: 'Recurring', href: '/panel/finance/recurring', icon: TbRepeat, permission: 'view_dashboard' },
            { name: 'Financial Goals', href: '/panel/finance/goals', icon: TbTarget, permission: 'view_dashboard' }
        ]
    },
    { name: 'Users', href: '/panel/users', icon: TbUsers, permission: 'manage_users' },
    {
        name: 'Access Control', icon: TbShieldLock,
        subItems: [
            { name: 'Roles', href: '/panel/roles', icon: TbUserShield, permission: 'manage_roles' },
            { name: 'Permissions', href: '/panel/roles/permissions', icon: TbKey, permission: 'manage_roles' }
        ]
    }
]

export const isSubActive = (pathname: string, href: string) =>
    pathname === href || (href === '/panel/finance/overview' && pathname === '/panel/finance')

/** Keeps only the entries the user may see; groups with no visible child are dropped. */
export function allowedNav(has: (p?: string) => boolean): NavItem[] {
    return PANEL_NAV.flatMap((item) => {
        if (!item.subItems) return has(item.permission) ? [item] : []
        const subs = item.subItems.filter((s) => has(s.permission))
        return subs.length ? [{ ...item, subItems: subs }] : []
    })
}

/** Open event so the top bar can trigger the sidebar's command palette. */
export const OPEN_SEARCH_EVENT = 'ds:open-search'
