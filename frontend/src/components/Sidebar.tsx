import { useEffect, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { TbChevronDown, TbSearch, TbArrowLeft } from 'react-icons/tb'
import { selectAuth } from '@/store/authSlice'
import { useAppSelector } from '@/store/hooks'
import PanelSearch from '@/components/PanelSearch'
import { allowedNav, isSubActive, OPEN_SEARCH_EVENT } from '@/config/panelNav'

interface Props { open: boolean; onClose: () => void }

export default function Sidebar({ open, onClose }: Props) {
    const { user } = useAppSelector(selectAuth)
    const { pathname } = useLocation()
    const navigate = useNavigate()
    const [group, setGroup] = useState<string | null>(() =>
        pathname.startsWith('/panel/finance') ? 'Personal Finance' : pathname.startsWith('/panel/roles') ? 'Access Control' : null)
    const [searchOpen, setSearchOpen] = useState(false)

    const permissions = useMemo(() => new Set(user?.role?.permissions?.map((p) => p.name)), [user])
    const items = useMemo(() => allowedNav((p) => !p || permissions.has(p)), [permissions])

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); setSearchOpen((v) => !v) }
        }
        const onOpen = () => setSearchOpen(true)
        window.addEventListener('keydown', onKey)
        window.addEventListener(OPEN_SEARCH_EVENT, onOpen)
        return () => { window.removeEventListener('keydown', onKey); window.removeEventListener(OPEN_SEARCH_EVENT, onOpen) }
    }, [])

    return (
        <>
            <aside className={`ds-side${open ? ' open' : ''}`} aria-label="Sidebar">
                <Link to="/panel/dashboard" className="ds-logo" onClick={onClose}>Finance<b>r</b></Link>
                <button type="button" className="ds-link" onClick={() => navigate(-1)} title="Go back"><TbArrowLeft size={20} /><span>Back</span></button>
                <button type="button" className="ds-search" onClick={() => setSearchOpen(true)} title="Search pages (Ctrl/Cmd+K)">
                    <TbSearch size={16} /><span>Search pages…</span><kbd>⌘K</kbd>
                </button>

                {items.map((item) => {
                    const Icon = item.icon
                    if (!item.subItems) {
                        return (
                            <Link key={item.name} to={item.href!} onClick={onClose} className={`ds-link${pathname === item.href ? ' on' : ''}`}>
                                <Icon width={20} height={20} /><span>{item.name}</span>
                            </Link>
                        )
                    }
                    const isOpen = group === item.name
                    const active = item.subItems.some((s) => isSubActive(pathname, s.href))
                    return (
                        <div key={item.name}>
                            <button type="button" className={`ds-link${active && !isOpen ? ' on' : ''}`} aria-expanded={isOpen} onClick={() => setGroup(isOpen ? null : item.name)}>
                                <Icon width={20} height={20} /><span>{item.name}</span>
                                <TbChevronDown size={16} className={`ds-chev${isOpen ? ' open' : ''}`} />
                            </button>
                            <div className={`ds-sub${isOpen ? ' open' : ''}`}>
                                <div>
                                    {item.subItems.map((s) => {
                                        const SubIcon = s.icon
                                        return (
                                            <Link key={s.name} to={s.href} onClick={onClose} tabIndex={isOpen ? 0 : -1} className={`ds-link${isSubActive(pathname, s.href) ? ' on' : ''}`}>
                                                <SubIcon width={18} height={18} /><span>{s.name}</span>
                                            </Link>
                                        )
                                    })}
                                </div>
                            </div>
                        </div>
                    )
                })}

                <div className="ds-foot"><span>Finance System</span><span>v1.X.X</span></div>
            </aside>
            {open && <div className="ds-scrim" onClick={onClose} />}
            {searchOpen && <PanelSearch open={searchOpen} onClose={() => setSearchOpen(false)} />}
        </>
    )
}
