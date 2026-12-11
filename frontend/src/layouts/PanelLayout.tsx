import { useLayoutEffect, useMemo, useRef, useState } from 'react'
import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { TbMenu2, TbSearch, TbSun, TbMoon } from 'react-icons/tb'
import Sidebar from '@/components/Sidebar'
import AdminGuard from '@/components/AdminGuard'
import { useTheme } from '@/context/useTheme'
import AppConfig from '@/config/AppConfig'
import { selectAuth } from '@/store/authSlice'
import { useAppSelector } from '@/store/hooks'
import { allowedNav, isSubActive, OPEN_SEARCH_EVENT } from '@/config/panelNav'

/** Pill navigation: siblings of the current section (finance pages, roles) or the top-level pages. */
function useTopLinks() {
    const { user } = useAppSelector(selectAuth)
    const { pathname } = useLocation()
    const permissions = useMemo(() => new Set(user?.role?.permissions?.map((p) => p.name)), [user])
    const items = useMemo(() => allowedNav((p) => !p || permissions.has(p)), [permissions])
    const group = items.find((i) => i.subItems?.some((s) => isSubActive(pathname, s.href)))
    const links = group
        ? group.subItems!.map((s) => ({ label: s.name, href: s.href, on: isSubActive(pathname, s.href) }))
        : items.flatMap((i) => i.href ? [{ label: i.name, href: i.href, on: pathname === i.href }] : [])
    return links.map((l) => (!group && !l.on && l.href !== '/panel/dashboard' && pathname.startsWith(l.href) ? { ...l, on: true } : l))
}

const PanelLayout = ({ children }: { children: ReactNode }) => {
    const { pathname } = useLocation()
    const { theme, toggleTheme } = useTheme()
    const { user } = useAppSelector(selectAuth)
    const links = useTopLinks()
    const [drawer, setDrawer] = useState(false)
    const [pill, setPill] = useState({ x: 0, w: 0, on: false })
    const navRef = useRef<HTMLElement>(null)

    useLayoutEffect(() => {
        const raf = requestAnimationFrame(() => {
            const a = navRef.current?.querySelector<HTMLElement>('a.on')
            setPill(a ? { x: a.offsetLeft, w: a.offsetWidth, on: true } : (p) => ({ ...p, on: false }))
        })
        return () => cancelAnimationFrame(raf)
    }, [pathname, links.length])

    const initials = user?.name ? user.name.split(' ').map((p) => p[0]).join('').slice(0, 2).toUpperCase() : 'U'

    return (
        <div className="ds">
            <Sidebar open={drawer} onClose={() => setDrawer(false)} />
            <main className="ds-main">
                <header className="ds-top">
                    <button className="ds-tb ds-burger" aria-label="Open menu" onClick={() => setDrawer(true)}><TbMenu2 size={20} /></button>
                    <nav className="ds-nav" aria-label="Section" ref={navRef}>
                        <span className="ds-pill" style={{ transform: `translateX(${pill.x}px)`, width: pill.w, opacity: pill.on ? 1 : 0 }} />
                        {links.map((l) => <Link key={l.href} to={l.href} className={l.on ? 'on' : ''} aria-current={l.on ? 'page' : undefined}>{l.label}</Link>)}
                    </nav>
                    <div className="ds-tools">
                        <button className="ds-tb" aria-label="Search pages" onClick={() => window.dispatchEvent(new Event(OPEN_SEARCH_EVENT))}><TbSearch size={20} /></button>
                        <button className="ds-tb" aria-label="Toggle theme" onClick={(e) => toggleTheme(e)}>
                            <span className="ds-spin" key={theme}>{theme === 'dark' ? <TbSun size={20} /> : <TbMoon size={20} />}</span>
                        </button>
                        <Link to="/profile" className="ds-av ds-av-img" aria-label="Profile">
                            {user?.avatar_url ? (
                                <img
                                    src={user.avatar_url.startsWith('https://')
                                        ? user.avatar_url
                                        : `${AppConfig.baseApiUrl?.replace('/api', '')}/${user.avatar_url}`}
                                    alt="Profile"
                                    className="w-full h-full rounded-full object-cover"
                                    referrerPolicy="no-referrer"
                                    onError={(e) => {
                                        (e.target as HTMLImageElement).src = '/img/default-profile.png';
                                    }}
                                />
                            ) : initials}
                        </Link>
                    </div>
                </header>
                <div className="ds-stage" key={pathname}>
                    <AdminGuard>{children}</AdminGuard>
                </div>
            </main>
        </div>
    )
}

export default PanelLayout
