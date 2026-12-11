import { useCallback, useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useTheme } from '@/context/useTheme';
import apiClient from '@/services/apiClient';
import AppConfig from '@/config/AppConfig';
import { useNotification } from '@/context/useNotification';
import { getErrorMessage } from '@/utils/error';

interface MonthlyTrend {
    month: string;
    income: number;
    expense: number;
}

interface Transaction {
    id: number;
    date: string;
    type: 'income' | 'expense';
    amount: number | string;
    currency?: string;
    category?: { name?: string };
    notes?: string;
}

interface DashboardAnalytics {
    summary?: {
        totalIncome?: number;
        totalExpense?: number;
        netBalance?: number;
        budgetUsagePercent?: number;
    };
    monthlyTrends?: MonthlyTrend[];
    expensesByCategory?: Record<string, number>;
    recentActivities?: { id: number; activity_type: string; description?: string; created_at?: string; user?: { name?: string } }[];
}

type View = 'dashboard' | 'transactions' | 'budgets' | 'goals' | 'activity';
type Key = 'hero' | 'market' | 'tx' | 'news' | 'risk';

const VIEWS: Record<View, Key[]> = {
    dashboard: ['hero', 'market', 'tx', 'news', 'risk'],
    transactions: ['tx'],
    budgets: ['market', 'risk'],
    goals: ['hero', 'risk'],
    activity: ['tx', 'news']
};

const NAV: { id: View; label: string; icon: string }[] = [
    { id: 'dashboard', label: 'Dashboard', icon: 'home' },
    { id: 'transactions', label: 'Transactions', icon: 'act' },
    { id: 'budgets', label: 'Budgets', icon: 'chart' },
    { id: 'goals', label: 'Goals', icon: 'save' },
    { id: 'activity', label: 'Activity', icon: 'bell' }
];

const PATHS: Record<string, string[]> = {
    home: ['M3 11l9-8 9 8v9a1 1 0 0 1-1 1h-5v-6h-6v6H4a1 1 0 0 1-1-1z'],
    chart: ['M3 17l6-6 4 4 8-9', 'M15 6h6v6'],
    card: ['M6 5h12a3 3 0 0 1 3 3v8a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3V8a3 3 0 0 1 3-3zM3 10h18'],
    save: ['M5 10c0-3 3-5 7-5s7 2 7 5-3 5-7 5-7-2-7-5z', 'M5 10v4c0 3 3 5 7 5s7-2 7-5v-4'],
    act: ['M3 12h4l3-8 4 16 3-8h4'],
    set: ['M9 12a3 3 0 1 0 6 0a3 3 0 1 0-6 0', 'M12 2v3M12 19v3M2 12h3M19 12h3M5 5l2 2M17 17l2 2M19 5l-2 2M7 17l-2 2'],
    bell: ['M6 17V11a6 6 0 0 1 12 0v6l2 2H4z', 'M10 21h4'],
    help: ['M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0', 'M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.7.4-1 1-1 1.7M12 17h.01'],
    out: ['M9 4H5a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h4M16 8l4 4-4 4M20 12H9'],
    ne: ['M7 17L17 7M8 7h9v9']
};

const Icon = ({ name, size = 20 }: { name: string; size?: number }) => (
    <svg className="ic" width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
        {PATHS[name].map((d, i) => <path key={i} d={d} />)}
    </svg>
);

const Verified = () => (
    <svg width="15" height="15" viewBox="0 0 24 24" aria-label="Verified">
        <circle cx="12" cy="12" r="10" fill="#2f8bff" />
        <path d="M8 12l3 3 5-6" fill="none" stroke="#fff" strokeWidth="2" strokeLinecap="round" />
    </svg>
);

function useCountUp(to: number, ms = 1800) {
    const [v, setV] = useState(0);
    useEffect(() => {
        let raf = 0;
        const t0 = performance.now();
        const tick = (t: number) => {
            const p = Math.min(1, (t - t0) / ms);
            setV(to * (1 - Math.pow(1 - p, 4)));
            if (p < 1) raf = requestAnimationFrame(tick);
        };
        raf = requestAnimationFrame(tick);
        return () => cancelAnimationFrame(raf);
    }, [to, ms]);
    return v;
}

const fmt = (n: number) => n.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

function buildPath(points: { x: number; y: number }[]): string {
    if (points.length === 0) return '';
    if (points.length === 1) return `M${points[0].x} ${points[0].y}`;
    let d = `M${points[0].x} ${points[0].y}`;
    for (let i = 0; i < points.length - 1; i++) {
        const p0 = points[Math.max(0, i - 1)];
        const p1 = points[i];
        const p2 = points[i + 1];
        const p3 = points[Math.min(points.length - 1, i + 2)];
        const cp1x = p1.x + (p2.x - p0.x) / 6;
        const cp1y = p1.y + (p2.y - p0.y) / 6;
        const cp2x = p2.x - (p3.x - p1.x) / 6;
        const cp2y = p2.y - (p3.y - p1.y) / 6;
        d += ` C${cp1x.toFixed(1)} ${cp1y.toFixed(1)} ${cp2x.toFixed(1)} ${cp2y.toFixed(1)} ${p2.x} ${p2.y}`;
    }
    return d;
}

const money = (y: number, maxY: number) => {
    const v = Math.max(0, Math.round((((124 - y) / 108) * maxY) / 10) * 10);
    return '$' + v.toLocaleString('en-US');
};

/* ---------- Wallet ---------- */
const Wallet = () => (
    <svg className="wallet" viewBox="0 0 300 230" aria-hidden="true">
        <defs>
            <linearGradient id="w1" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stopColor="#ffc13b" /><stop offset=".5" stopColor="#ff7a1a" /><stop offset="1" stopColor="#d93a10" /></linearGradient>
            <linearGradient id="w2" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stopColor="#a98bff" /><stop offset="1" stopColor="#5a2bd6" /></linearGradient>
            <radialGradient id="glow" cx=".6" cy=".4" r=".6"><stop offset="0" stopColor="#ff7a1a" stopOpacity=".35" /><stop offset="1" stopColor="#ff7a1a" stopOpacity="0" /></radialGradient>
        </defs>
        <rect width="300" height="230" fill="url(#glow)" />
        <rect x="110" y="8" width="90" height="120" rx="14" fill="#ffb02e" transform="rotate(-18 150 70)" />
        <rect x="140" y="0" width="90" height="120" rx="14" fill="#7c4bff" transform="rotate(12 180 60)" />
        <rect x="40" y="70" width="270" height="150" rx="30" fill="url(#w1)" />
        <path d="M60 90h180" stroke="#fff" strokeOpacity=".35" strokeWidth="3" strokeLinecap="round" />
        <path d="M175 120l130 -10v70l-130 10a22 22 0 0 1 0 -70z" fill="url(#w2)" />
        <circle cx="210" cy="152" r="16" fill="#8d63ff" stroke="#c9b6ff" strokeWidth="3" />
    </svg>
);

/* ---------- charts ---------- */
const YAxis = ({ maxY }: { maxY: number }) => {
    const fmtY = (v: number) => (v >= 1000 ? `$${Math.round(v / 1000)}k` : `$${Math.round(v)}`);
    return (
        <g className="ax">
            <text x="0" y="20">{fmtY(maxY)}</text>
            <text x="4" y="56">{fmtY(maxY * 0.8)}</text>
            <text x="4" y="92">{fmtY(maxY * 0.4)}</text>
            <text x="8" y="128">$0</text>
        </g>
    );
};

const LineChart = ({ trends }: { trends: MonthlyTrend[] }) => {
    const p1 = useRef<SVGPathElement>(null);
    const [hv, setHv] = useState<{ x: number; y: number } | null>(null);
    const at = (p: SVGPathElement, x: number) => {
        let lo = 0, hi = p.getTotalLength();
        for (let i = 0; i < 22; i++) {
            const m = (lo + hi) / 2;
            if (p.getPointAtLength(m).x < x) lo = m; else hi = m;
        }
        return p.getPointAtLength(hi).y;
    };
    const move = (e: React.MouseEvent<SVGSVGElement>) => {
        const r = e.currentTarget.getBoundingClientRect();
        const n = trends.length;
        const step = n > 1 ? (410 - 52) / (n - 1) : 0;
        const base = n <= 1 ? 52 + (410 - 52) / 2 : 52;
        const minX = base, maxX = base + step * Math.max(0, n - 1);
        const x = Math.max(minX, Math.min(maxX, ((e.clientX - r.left) / r.width) * 420));
        if (p1.current) setHv({ x, y: at(p1.current, x) });
    };

    if (trends.length === 0) {
        return <div className="h-full flex items-center justify-center text-sm text-slate-500">No trend data yet.</div>;
    }
    // portfolio value = cumulative net balance over time
    const portfolio: number[] = [];
    let acc = 0;
    for (const t of trends) {
        acc += (t.income - t.expense);
        portfolio.push(acc);
    }
    const maxY = Math.max(1, ...portfolio);
    const minY = Math.min(0, ...portfolio);
    const range = Math.max(1, maxY - minY);
    const yFor = (v: number) => 124 - ((v - minY) / range) * 108;
    const n = trends.length;
    const step = n > 1 ? (410 - 52) / (n - 1) : 0;
    const base = n <= 1 ? 52 + (410 - 52) / 2 : 52;
    const pts = trends.map((_t, i) => ({ x: base + i * step, y: yFor(portfolio[i]) }));
    const d = buildPath(pts);
    const monthX = (i: number) => base + i * step;
    const growth = portfolio.length > 1 ? ((portfolio[portfolio.length - 1] - portfolio[0]) / Math.max(1, Math.abs(portfolio[0]) || 1)) * 100 : 0;

    return (
        <svg className="scrub" viewBox="0 0 420 190" role="img" aria-label="Portfolio value" onMouseMove={move} onMouseLeave={() => setHv(null)}>
            <defs>
                <linearGradient id="gPort" gradientUnits="userSpaceOnUse" x1="52" x2="410" y1="0" y2="0"><stop offset="0" stopColor="#ff3d6e" /><stop offset=".5" stopColor="#7c4bff" /><stop offset="1" stopColor="#28b8ff" /></linearGradient>
                <linearGradient id="aPort" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor="#7c4bff" stopOpacity=".38" /><stop offset="1" stopColor="#7c4bff" stopOpacity="0" /></linearGradient>
                <filter id="fGlowA" x="-10%" y="-30%" width="120%" height="160%"><feGaussianBlur stdDeviation="3.5" /></filter>
            </defs>
            <YAxis maxY={maxY} />
            <path d="M44 16H410M44 52H410M44 88H410M44 124H410" stroke="var(--line)" strokeDasharray="3 5" />
            <path className="fade" d={`${d} L${pts[pts.length - 1].x} 124 L${pts[0].x} 124 Z`} fill="url(#aPort)" />
            <path className="draw" pathLength={1} d={d} fill="none" stroke="url(#gPort)" strokeWidth="7" opacity=".4" filter="url(#fGlowA)" />
            <path ref={p1} className="draw" pathLength={1} d={d} fill="none" stroke="url(#gPort)" strokeWidth="3" strokeLinecap="round" />
            {hv ? (
                <g>
                    <line x1={hv.x} x2={hv.x} y1="16" y2="124" stroke="var(--mu)" strokeDasharray="2 3" />
                    <circle cx={hv.x} cy={hv.y} r="5" fill="#fff" stroke="#7c4bff" strokeWidth="2" />
                    <foreignObject x={Math.min(hv.x - 30, 340)} y={Math.max(0, hv.y - 30)} width="76" height="22"><div className="tag">{money(hv.y, maxY)}</div></foreignObject>
                </g>
            ) : (
                <g className="fade">
                    {pts.length >= 1 && <circle cx={pts[pts.length - 1].x} cy={pts[pts.length - 1].y} r="4" fill="#fff" />}
                    {pts.length > 1 && (
                        <foreignObject x={Math.min(pts[Math.floor(pts.length / 2)].x - 10, 340)} y={Math.max(0, pts[Math.floor(pts.length / 2)].y - 28)} width="90" height="22"><div className="tag">{growth >= 0 ? '+' : ''}{growth.toFixed(1)}% ▲</div></foreignObject>
                    )}
                </g>
            )}
            <g className="ax">{trends.map((m, i) => <text key={m.month + i} x={monthX(i)} y="158" textAnchor="middle">{m.month.slice(0, 3)}</text>)}</g>
        </svg>
    );
};

const IncomeExpenseChart = ({ trends }: { trends: MonthlyTrend[] }) => {
    const p1 = useRef<SVGPathElement>(null);
    const p2 = useRef<SVGPathElement>(null);
    const [hv, setHv] = useState<{ x: number; y1: number; y2: number } | null>(null);
    const at = (p: SVGPathElement, x: number) => {
        let lo = 0, hi = p.getTotalLength();
        for (let i = 0; i < 22; i++) {
            const m = (lo + hi) / 2;
            if (p.getPointAtLength(m).x < x) lo = m; else hi = m;
        }
        return p.getPointAtLength(hi).y;
    };
    const move = (e: React.MouseEvent<SVGSVGElement>) => {
        const r = e.currentTarget.getBoundingClientRect();
        const n = trends.length;
        const step = n > 1 ? (410 - 52) / (n - 1) : 0;
        const base = n <= 1 ? 52 + (410 - 52) / 2 : 52;
        const minX = base, maxX = base + step * Math.max(0, n - 1);
        const x = Math.max(minX, Math.min(maxX, ((e.clientX - r.left) / r.width) * 420));
        if (p1.current && p2.current) setHv({ x, y1: at(p1.current, x), y2: at(p2.current, x) });
    };

    if (trends.length === 0) {
        return <div className="h-full flex items-center justify-center text-sm text-slate-500">No trend data yet.</div>;
    }
    const maxY = Math.max(1, ...trends.flatMap((t) => [t.income, t.expense]));
    const yFor = (v: number) => 124 - (v / maxY) * 108;
    const n = trends.length;
    const step = n > 1 ? (410 - 52) / (n - 1) : 0;
    const base = n <= 1 ? 52 + (410 - 52) / 2 : 52;
    const pts1 = trends.map((t, i) => ({ x: base + i * step, y: yFor(t.income) }));
    const pts2 = trends.map((t, i) => ({ x: base + i * step, y: yFor(t.expense) }));
    const d1 = buildPath(pts1);
    const d2 = buildPath(pts2);
    const monthX = (i: number) => base + i * step;

    return (
        <svg className="scrub" viewBox="0 0 420 190" role="img" aria-label="Income vs expense" onMouseMove={move} onMouseLeave={() => setHv(null)}>
            <defs>
                <linearGradient id="gInc" gradientUnits="userSpaceOnUse" x1="52" x2="410" y1="0" y2="0"><stop offset="0" stopColor="#1fd37a" /><stop offset=".55" stopColor="#28b8ff" /><stop offset="1" stopColor="#7c4bff" /></linearGradient>
                <linearGradient id="gExp" gradientUnits="userSpaceOnUse" x1="52" x2="410" y1="0" y2="0"><stop offset="0" stopColor="#ff4a1c" /><stop offset=".5" stopColor="#ff3d6e" /><stop offset="1" stopColor="#8b5cf6" /></linearGradient>
                <linearGradient id="aInc" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor="#28b8ff" stopOpacity=".32" /><stop offset="1" stopColor="#28b8ff" stopOpacity="0" /></linearGradient>
                <linearGradient id="aExp" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor="#ff4a1c" stopOpacity=".28" /><stop offset="1" stopColor="#ff4a1c" stopOpacity="0" /></linearGradient>
                <filter id="fGlowB" x="-10%" y="-30%" width="120%" height="160%"><feGaussianBlur stdDeviation="3.5" /></filter>
            </defs>
            <YAxis maxY={maxY} />
            <path d="M44 16H410M44 52H410M44 88H410M44 124H410" stroke="var(--line)" strokeDasharray="3 5" />
            <path className="fade" d={`${d1} L${pts1[pts1.length - 1].x} 124 L${pts1[0].x} 124 Z`} fill="url(#aInc)" />
            <path className="fade" d={`${d2} L${pts2[pts2.length - 1].x} 124 L${pts2[0].x} 124 Z`} fill="url(#aExp)" />
            <path className="draw" pathLength={1} d={d1} fill="none" stroke="url(#gInc)" strokeWidth="7" opacity=".4" filter="url(#fGlowB)" />
            <path className="draw" pathLength={1} style={{ animationDelay: '.5s' }} d={d2} fill="none" stroke="url(#gExp)" strokeWidth="7" opacity=".4" filter="url(#fGlowB)" />
            <path ref={p1} className="draw" pathLength={1} d={d1} fill="none" stroke="url(#gInc)" strokeWidth="3" strokeLinecap="round" />
            <path ref={p2} className="draw" pathLength={1} style={{ animationDelay: '.5s' }} d={d2} fill="none" stroke="url(#gExp)" strokeWidth="3" strokeLinecap="round" />
            {hv ? (
                <g>
                    <line x1={hv.x} x2={hv.x} y1="16" y2="124" stroke="var(--mu)" strokeDasharray="2 3" />
                    <circle cx={hv.x} cy={hv.y1} r="5" fill="#fff" stroke="#28b8ff" strokeWidth="2" />
                    <circle cx={hv.x} cy={hv.y2} r="5" fill="#fff" stroke="#ff3d6e" strokeWidth="2" />
                    <foreignObject x={Math.min(hv.x - 30, 340)} y={Math.max(0, hv.y1 - 30)} width="76" height="22"><div className="tag">{money(hv.y1, maxY)}</div></foreignObject>
                    <foreignObject x={Math.min(hv.x - 30, 340)} y={Math.min(150, hv.y2 + 10)} width="76" height="22"><div className="tag">{money(hv.y2, maxY)}</div></foreignObject>
                </g>
            ) : (
                <g className="fade">
                    {pts1.length >= 1 && <circle cx={pts1[pts1.length - 1].x} cy={pts1[pts1.length - 1].y} r="4" fill="#fff" />}
                    {pts2.length >= 1 && <circle cx={pts2[pts2.length - 1].x} cy={pts2[pts2.length - 1].y} r="4" fill="#fff" />}
                </g>
            )}
            <g className="ax">{trends.map((m, i) => <text key={m.month + i} x={monthX(i)} y="158" textAnchor="middle">{m.month.slice(0, 3)}</text>)}</g>
        </svg>
    );
};

const BarChart = ({ trends }: { trends: MonthlyTrend[] }) => {
    const [sel, setSel] = useState<number | null>(null);
    const [hv, setHv] = useState<number | null>(null);
    const cur = hv ?? sel;
    if (trends.length === 0) {
        return <div className="h-full flex items-center justify-center text-sm text-slate-500">No trend data yet.</div>;
    }
    const maxExp = Math.max(1, ...trends.map((t) => t.expense));
    const colors = ['#ff4a1c', '#ffc928', '#13d88f', '#8b5cf6'];
    const n = trends.length;
    const barW = n <= 2 ? 96 : n <= 4 ? 64 : 34;
    const gap = 14;
    const totalW = n * barW + (n - 1) * gap;
    const avail = 410 - 52;
    const groupStart = 52 + Math.max(0, (avail - totalW) / 2);
    const xFor = (i: number) => groupStart + i * (barW + gap);
    return (
        <svg viewBox="0 0 420 190" role="img" aria-label="Monthly expenses">
            <YAxis maxY={maxExp} />
            <line x1="44" x2="410" y1="16" y2="16" stroke="var(--line)" strokeDasharray="3 5" />
            {trends.map((t, i) => {
                const x = xFor(i);
                const h = (t.expense / maxExp) * 104;
                const on = cur === i;
                const c = colors[i % colors.length];
                return (
                    <g key={t.month + i} className="bar" tabIndex={0} role="button" aria-pressed={sel === i} aria-label={`${t.month} ${t.expense}`}
                        onMouseEnter={() => setHv(i)} onMouseLeave={() => setHv(null)} onClick={() => setSel(sel === i ? null : i)}
                        onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ' ') setSel(sel === i ? null : i); }}>
                        <rect x={x - 4} y="6" width="42" height="128" fill="transparent" />
                        <rect className="grow" style={{ '--d': `${i * 70}ms`, opacity: cur === null || on ? 1 : 0.4 } as React.CSSProperties}
                            x={x} y={124 - h} width="34" height={h} rx="6" fill={on ? 'var(--mu)' : c} />
                        <text className="ax" x={x + 17} y="158" textAnchor="middle">{t.month.slice(0, 3)}</text>
                    </g>
                );
            })}
            {cur === null ? (
                <g className="fade">
                    <foreignObject x="170" y="-4" width="80" height="22"><div className="tag" style={{ textAlign: 'center' }}>expenses</div></foreignObject>
                </g>
            ) : (
                <foreignObject x={Math.min(xFor(cur) - 18, 350)} y={Math.max(0, 124 - (trends[cur].expense / maxExp) * 104 - 28)} width="76" height="22" className="fade">
                    <div className="tag">{money(124 - (trends[cur].expense / maxExp) * 104, maxExp)}</div>
                </foreignObject>
            )}
        </svg>
    );
};

/* ---------- Gauge ---------- */
const LEVELS = [
    { name: 'Conservative', r: 47, c: '#ff4a1c', a: [148, 118] as [number, number] },
    { name: 'Balanced', r: 81, c: '#ffc928', a: [114, 84] as [number, number] },
    { name: 'Growth', r: 115, c: '#13d88f', a: [80, 50] as [number, number] },
    { name: 'Aggressive', r: 153, c: '#8b5cf6', a: [46, 8] as [number, number] }
];

const Gauge = ({ value }: { value: number }) => {
    const initLv = value < 25 ? 0 : value < 50 ? 1 : value < 75 ? 2 : 3;
    const [lv, setLv] = useState(initLv);
    const [armed, setArmed] = useState(false);
    useEffect(() => { const t = window.setTimeout(() => setArmed(true), 700); return () => window.clearTimeout(t); }, []);
    const cx = 160, cy = 180, R = 118;
    const pt = (a: number, r: number) =>
        `${(cx + r * Math.cos((a * Math.PI) / 180)).toFixed(1)} ${(cy - r * Math.sin((a * Math.PI) / 180)).toFixed(1)}`;
    return (
        <>
            <svg className="gauge" viewBox="0 0 320 200" role="group" aria-label="Risk profile gauge">
                <path d={`M${pt(180, R)} A${R} ${R} 0 0 1 ${pt(152, R)}`} fill="none" stroke="var(--inner)" strokeWidth="42" />
                {LEVELS.map((l, i) => (
                    <path key={l.name} className="seg" pathLength={1} tabIndex={0} role="button" aria-label={l.name} aria-pressed={lv === i}
                        style={{ '--d': `${i * 140}ms`, strokeWidth: lv === i ? 52 : 42, opacity: lv === i ? 1 : 0.5 } as React.CSSProperties}
                        d={`M${pt(l.a[0], R)} A${R} ${R} 0 0 1 ${pt(l.a[1], R)}`} fill="none" stroke={l.c}
                        onClick={() => setLv(i)} onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ' ') setLv(i); }} />
                ))}
                <g style={{ transformOrigin: '160px 180px', transform: `rotate(${armed ? LEVELS[lv].r : 0}deg)`, transition: 'transform 1.1s cubic-bezier(.34,1.56,.64,1)', pointerEvents: 'none' }}>
                    <path d="M160 192L110 176L160 166L212 178Z" fill="#2a2a2e" />
                </g>
                <circle cx="160" cy="180" r="10" fill="var(--card)" stroke="#2a2a2e" strokeWidth="3" style={{ pointerEvents: 'none' }} />
            </svg>
            <div className="glabel">
                <b key={lv} style={{ color: LEVELS[lv].c }}>{LEVELS[lv].name}</b>
                <small>Budget usage: {value.toFixed(1)}%</small>
            </div>
        </>
    );
};

/* ---------- Card ---------- */
type CardProps = { k: Key; title?: string; className?: string; tilt?: boolean; focus: Key | null; onFocus: (k: Key) => void; children: React.ReactNode };
const Card = ({ k, title, className = '', tilt, focus, onFocus, children }: CardProps) => {
    const move = (e: React.MouseEvent<HTMLElement>) => {
        const r = e.currentTarget.getBoundingClientRect();
        e.currentTarget.style.setProperty('--mx', String(((e.clientX - r.left) / r.width - 0.5) * 2));
        e.currentTarget.style.setProperty('--my', String(((e.clientY - r.top) / r.height - 0.5) * 2));
    };
    const leave = (e: React.MouseEvent<HTMLElement>) => {
        e.currentTarget.style.setProperty('--mx', '0');
        e.currentTarget.style.setProperty('--my', '0');
    };
    return (
        <section className={`card ${className}`} onMouseMove={tilt ? move : undefined} onMouseLeave={tilt ? leave : undefined}>
            {title && <h2>{title}</h2>}
            {title && (
                <button className={`arrow${focus === k ? ' on' : ''}`} aria-label={`Open ${title}`} aria-pressed={focus === k} onClick={() => onFocus(k)}>
                    <Icon name="ne" size={13} />
                </button>
            )}
            {children}
        </section>
    );
};

/* ---------- Main ---------- */
export default function Dashboard() {
    const { notify } = useNotification();
    const navigate = useNavigate();

    const [analytics, setAnalytics] = useState<DashboardAnalytics | null>(null);
    const [transactions, setTransactions] = useState<Transaction[]>([]);
    const [loading, setLoading] = useState(true);

    const view: View = 'dashboard';
    const [focus, setFocus] = useState<Key | null>(null);
    const { theme, toggleTheme } = useTheme();
    const light = theme === 'light';
    const [hide, setHide] = useState(false);
    const [following, setFollowing] = useState<string[]>([]);
    const [liked, setLiked] = useState<string[]>([]);
    const [selTx, setSelTx] = useState<string | null>(null);
    const [toast, setToast] = useState('');
    const timer = useRef<number | undefined>(undefined);

    const say = (m: string) => {
        setToast(m);
        window.clearTimeout(timer.current);
        timer.current = window.setTimeout(() => setToast(''), 2200);
    };
    const ROUTES: Record<View, string> = {
        dashboard: '/panel/dashboard',
        transactions: '/panel/finance/transactions',
        budgets: '/panel/finance/budgets',
        goals: '/panel/finance/goals',
        activity: '/settings',
    };
    const go = (v: View) => { navigate(ROUTES[v]); };
    const flip = () => { toggleTheme(); say(light ? 'Dark mode' : 'Light mode'); };

    useEffect(() => () => window.clearTimeout(timer.current), []);

    useEffect(() => {
        const h = (e: KeyboardEvent) => {
            if (e.metaKey || e.ctrlKey || e.altKey) return;
            const n = Number(e.key);
            if (n >= 1 && n <= NAV.length) go(NAV[n - 1].id);
            else if (e.key === 't') flip();
            else if (e.key === 'Escape') setFocus(null);
        };
        window.addEventListener('keydown', h);
        return () => window.removeEventListener('keydown', h);
    });

    const fetchData = useCallback(async () => {
        try {
            setLoading(true);
            const [aRes, tRes] = await Promise.all([
                apiClient.get('/analytics/dashboard'),
                apiClient.get('/transactions', { params: { limit: 8 } })
            ]);
            setAnalytics(aRes.data?.data || null);
            const tx = tRes.data?.data;
            setTransactions(Array.isArray(tx) ? tx : (tx?.transactions || []));
        } catch (error) {
            notify(getErrorMessage(error, 'Error fetching dashboard data'), 'error');
        } finally {
            setLoading(false);
        }
    }, [notify]);

    useEffect(() => {
        document.title = `Dashboard ${AppConfig.exTitle}`;
        fetchData();
    }, [fetchData]);

    const summary = analytics?.summary || {};
    const monthlyTrends = analytics?.monthlyTrends || [];
    const netBalance = summary.netBalance || 0;
    const budgetUsage = summary.budgetUsagePercent || 0;
    const recentActivities = analytics?.recentActivities || [];

    const total = useCountUp(netBalance);

    const ks = focus ? [focus] : VIEWS[view];
    const has = (k: Key) => ks.includes(k);
    const onFocus = (k: Key) => setFocus(focus === k ? null : k);
    const cp = { focus, onFocus };

    const leftN = Number(has('hero')) + Number(has('market')) + Number(has('news'));
    const rightN = Number(has('tx')) + Number(has('risk'));

    const recentTx = transactions.slice(0, 6);

    const toggle = (list: string[], set: (v: string[]) => void, id: string) =>
        set(list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);

    // group transactions by date
    const groupedTx: { date: string; rows: Transaction[] }[] = [];
    const txMap = new Map<string, Transaction[]>();
    for (const t of recentTx) {
        const d = t.date ? new Date(t.date).toLocaleDateString() : 'Unknown';
        if (!txMap.has(d)) txMap.set(d, []);
        txMap.get(d)!.push(t);
    }
    for (const [date, rows] of txMap) groupedTx.push({ date, rows });

    if (loading) {
        return (
            <div className="min-h-screen bg-[#0b0b0c] flex items-center justify-center text-slate-400">
                Loading dashboard...
            </div>
        );
    }

    return (
        <div className="dt" data-theme={light ? 'light' : 'dark'}>
            <style>{CSS}</style>

            <main className="main">
                <div className="stage" key={`${view}-${focus}`}>
{(leftN > 0 || rightN > 0) && (
                        <div className={`grid${leftN > 0 && rightN > 0 ? '' : ' solo'}`}>
                            {leftN > 0 && (
                                <div className="left">
                                    {has('hero') && (
                                        <Card k="hero" className="hero" tilt {...cp}>
                                            <p>Total Portfolio Value</p>
                                            <button className="big" onClick={() => setHide(!hide)} aria-label={hide ? 'Show balance' : 'Hide balance'}>
                                                <small>$</small>{hide ? '••••••' : fmt(total)}
                                            </button>
                                            <div className="chips">
                                                <span className="chip up">▲ Income ${hide ? '••••' : fmt(summary.totalIncome || 0)}</span>
                                                <span className="chip dn">▼ Expense ${hide ? '••••' : fmt(summary.totalExpense || 0)}</span>
                                            </div>
                                            <div className="wal"><Wallet /></div>
                                        </Card>
                                    )}
                                    {has('market') && (
                                        <Card k="market" title="Portfolio overview" {...cp}>
                                            <div className="charts">
                                                <div className="cbox"><div className="cap"><b>Portfolio value</b><span>cumulative net</span></div><div className="h-44"><LineChart trends={monthlyTrends} /></div></div>
                                                <div className="cbox"><div className="cap"><b>Income vs expense</b><span><i style={{ background: 'linear-gradient(90deg,#1fd37a,#7c4bff)' }} />Income <i style={{ background: 'linear-gradient(90deg,#ff4a1c,#8b5cf6)' }} />Expense</span></div><div className="h-44"><IncomeExpenseChart trends={monthlyTrends} /></div></div>
                                                <div className="cbox"><div className="cap"><b>Expenses</b><span>by month</span></div><div className="h-44"><BarChart trends={monthlyTrends} /></div></div>
                                            </div>
                                        </Card>
                                    )}
                            {has('news') && (
                                <Card k="news" title="Activity feed" {...cp}>
                                    <div className="news">
                                        <div className="box">
                                            <h3>You might like</h3>
                                            {recentActivities.length === 0 ? (
                                                <p className="text-sm text-slate-500">No recent activity.</p>
                                            ) : (
                                                Array.from(new Map(recentActivities.map((a) => [a.user?.name || 'System', a])).values()).slice(0, 3).map((a) => {
                                                    const on = following.includes(String(a.id));
                                                    return (
                                                        <div className="fl" key={a.id}>
                                                            <div className="pic" style={{ background: 'var(--color-indigo-500)' }}>{(a.user?.name || a.activity_type || 'A').charAt(0).toUpperCase()}</div>
                                                            <div>
                                                                <b>{a.user?.name || 'System'}<Verified /></b>
                                                                <small>{a.activity_type}</small>
                                                            </div>
                                                            <button className={on ? 'on' : ''} onClick={() => toggle(following, setFollowing, String(a.id))}>{on ? 'Following' : 'Follow'}</button>
                                                        </div>
                                                    );
                                                })
                                            )}
                                        </div>
                                        <div>
                                            {recentActivities.length === 0 ? (
                                                <p className="text-sm text-slate-500">No recent activity.</p>
                                            ) : (
                                                recentActivities.slice(0, 6).map((a, pi) => {
                                                    const l = liked.includes(String(a.id));
                                                    return (
                                                        <div className="box post" key={a.id}>
                                                            <div className="pic" style={{ background: 'var(--ds-ac)' }}>{(a.user?.name || 'S').charAt(0).toUpperCase()}</div>
                                                            <div>
                                                                <b>{a.user?.name || 'System'}<Verified /><small>{a.created_at ? new Date(a.created_at).toLocaleDateString() : ''}</small></b>
                                                                <p>{a.description || a.activity_type}</p>
                                                                <button className={`like${l ? ' on' : ''}`} aria-pressed={l} onClick={() => toggle(liked, setLiked, String(a.id))}>
                                                                    <span key={String(l)}>♥</span> {[128, 64][pi % 2] + (l ? 1 : 0)}
                                                                </button>
                                            </div>
                                                        </div>
                                                    );
                                                })
                                            )}
                                        </div>
                                    </div>
                                </Card>
                            )}
                                </div>
                            )}
                            {rightN > 0 && (
                                <div className="right">
                            {has('tx') && (
                                <Card k="tx" title="Recent transactions" {...cp}>
                                    {recentTx.length === 0 ? (
                                        <p className="text-sm text-slate-500">No transactions yet.</p>
                                    ) : (
                                        groupedTx.map((g) => (
                                            <div className="grp" key={g.date}>
                                                <small>{g.date}</small>
                                                {g.rows.map((r, ri) => {
                                                    const isIncome = r.type === 'income';
                                                    const rowKey = `${r.id}`;
                                                    return (
                                                        <div className={`row${selTx === rowKey ? ' sel' : ''}`} key={r.id} role="button" tabIndex={0} style={{ '--r': ri } as React.CSSProperties}
                                                            onClick={() => { setSelTx(selTx === rowKey ? null : rowKey); say(`${r.category?.name || r.notes || 'Transaction'} · ${isIncome ? '+' : '-'}${Number(r.amount).toFixed(2)} ${r.currency || ''}`); }}
                                                            onKeyDown={(e) => { if (e.key === 'Enter') setSelTx(rowKey); }}>
                                                            <div className="pic" style={{ background: isIncome ? 'var(--g-500)' : 'var(--ds-ac)' }}>
                                                                {(r.category?.name || 'T').charAt(0).toUpperCase()}
                                                            </div>
                                                            <div>
                                                                <div className="n">{r.category?.name || r.notes || 'Transaction'}</div>
                                                                <div className="d">{r.date ? new Date(r.date).toLocaleDateString() : ''}</div>
                                                            </div>
                                                            <div className={`a ${isIncome ? 'up' : 'dn'}`}>
                                                                {isIncome ? '+' : '-'} {Number(r.amount).toFixed(2)} {r.currency || ''}
                                                                <small>{r.currency || ''}</small>
                                                            </div>
                                                        </div>
                                                    );
                                                })}
                                            </div>
                                        ))
                                    )}
                                </Card>
                            )}
                            {has('risk') && (
                                <Card k="risk" title="Risk analysis" {...cp}>
                                    <Gauge value={budgetUsage} />
                                </Card>
                            )}
                                </div>
                            )}
                        </div>
                    )}
                </div>
            </main>

            <div id="toast" role="status" aria-live="polite" className={toast ? 'show' : ''}>{toast}</div>
        </div>
    );
}

/* ---------- styles ---------- */
const CSS = `
@import url('https://fonts.googleapis.com/css2?family=Urbanist:wght@400;500;600;700&display=swap');
.dt{--bg:#141416;--shell:#0b0b0c;--card:#101012;--inner:#17171a;--line:#232327;--tx:#f4f4f5;--mu:#8b8b93;--ac:#ff4a1c;--up:#1fd37a;--dn:#ff4a3a;--chip:#fff;--chipt:#111;
 display:grid;grid-template-columns:1fr;min-height:100vh;background:var(--shell);color:var(--tx);font-family:'Urbanist',system-ui,-apple-system,'Segoe UI',sans-serif}
.dt[data-theme="light"]{--bg:#e9e9ee;--shell:#f6f6f8;--card:#fff;--inner:#f1f1f4;--line:#e2e2e8;--tx:#16161a;--mu:#6c6c76;--chip:#16161a;--chipt:#fff}
.dt *,.dt *::before,.dt *::after{box-sizing:border-box}
.dt svg{display:block}
.dt .ic{fill:none;stroke:currentColor;stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round;flex:none}
.dt .side{padding:32px 18px;border-right:1px solid var(--line);display:flex;flex-direction:column;gap:6px;position:sticky;top:0;height:100vh;overflow-y:auto}
.dt .logo{font-weight:700;font-size:28px;letter-spacing:.5px;padding:0 12px 28px}
.dt .logo b{color:var(--ac)}
.dt .side a{display:flex;align-items:center;gap:14px;padding:13px 14px;border-radius:16px;color:var(--mu);text-decoration:none;font-size:15px;font-weight:500}
.dt .side a:hover{background:var(--inner);color:var(--tx)}
.dt .side a.on{background:var(--ac);color:#fff}
.dt a:focus-visible,.dt button:focus-visible{outline:2px solid var(--ac);outline-offset:2px}
.dt .sp{flex:1}
.dt .upg{margin:14px 4px 6px;padding:16px;border-radius:20px;background:linear-gradient(145deg,#ff4a1c,#7a3cff);color:#fff;font-size:13px;line-height:1.4;cursor:pointer}
.dt .upg strong{display:block;font-size:15px;margin-bottom:4px}
.dt .main{padding:28px 28px 32px;min-width:0}
.dt .top{display:flex;align-items:center;justify-content:space-between;gap:16px;margin-bottom:28px}
.dt .nav{display:flex;gap:4px;background:var(--card);border:1px solid var(--line);padding:6px;border-radius:99px;overflow-x:auto;position:relative}
.dt .nav a{padding:10px 20px;border-radius:99px;font-size:15px;color:var(--tx);text-decoration:none;white-space:nowrap;position:relative;z-index:1;transition:color .25s}
.dt .nav a.on{color:#fff}
.dt .pill{position:absolute;top:6px;bottom:6px;left:0;border-radius:99px;background:var(--ac);transition:transform .5s cubic-bezier(.3,1.3,.5,1),width .5s cubic-bezier(.3,1.3,.5,1),opacity .2s}
.dt .tools{display:flex;gap:12px;align-items:center}
.dt .tb{width:46px;height:46px;border-radius:50%;border:0;display:grid;place-items:center;background:var(--chip);color:var(--chipt);cursor:pointer;position:relative}
.dt .tb i{position:absolute;top:11px;right:12px;width:8px;height:8px;border-radius:50%;background:var(--ac)}
.dt .av{width:46px;height:46px;border-radius:50%;background:var(--inner);display:grid;place-items:center;font-size:13px;font-weight:600;color:var(--mu);cursor:pointer}
.dt .grid,.dt .bottom{display:grid;grid-template-columns:minmax(0,1.75fr) minmax(0,1fr);gap:22px}
.dt .bottom{margin-top:22px}
.dt .solo{grid-template-columns:1fr}
.dt .card{background:var(--card);border:1px solid var(--line);border-radius:28px;padding:26px 28px;position:relative;min-width:0;animation:rise .7s cubic-bezier(.2,.8,.2,1) both;animation-delay:calc(var(--i,0)*90ms);transition:border-color .25s}
.dt .card:hover{border-color:#3a3a42}
.dt .card h2{margin:0;font-weight:500;font-size:22px}
.dt .arrow{position:absolute;top:22px;right:24px;width:32px;height:32px;border-radius:50%;border:1px solid var(--line);background:transparent;color:var(--tx);display:grid;place-items:center;cursor:pointer;transition:background .2s,border-color .2s,color .2s,transform .2s}
.dt .arrow.on{background:var(--ac);border-color:var(--ac);color:#fff}
.dt .arrow:hover{background:var(--ac);border-color:var(--ac);color:#fff;transform:rotate(45deg)}
.dt .left,.dt .right{display:flex;flex-direction:column;gap:22px;min-width:0}
.dt .left>.card:last-child,.dt .right>.card:last-child{flex:1}
.dt .hero{overflow:hidden;min-height:200px}
.dt .hero p{margin:0;font-size:22px}
.dt .big{font-size:84px;font-weight:600;letter-spacing:-2px;margin-top:14px;line-height:1;background:none;border:0;padding:0;color:inherit;font-family:inherit;display:block;text-align:left;cursor:pointer;font-variant-numeric:tabular-nums}
.dt .big small{font-size:38px;font-weight:500;margin-right:4px;vertical-align:top;position:relative;top:14px}
.dt .big:active{transform:scale(.98)}
.dt .wal{position:absolute;right:-10px;top:-6px;width:300px;height:230px;transition:transform .25s ease-out;transform:translate(calc(var(--mx,0)*16px),calc(var(--my,0)*10px)) rotate(calc(var(--mx,0)*3deg))}
.dt .wallet{width:300px;height:230px;animation:float 5s ease-in-out infinite}
.dt .charts{display:grid;grid-template-columns:repeat(3,1fr);gap:20px;margin-top:14px}
.dt .tag{font-size:11px;background:#1d1d21;border:1px solid #33333a;color:#fff;border-radius:99px;padding:3px 9px;width:fit-content}
.dt .ax{fill:var(--mu);font-size:11px;font-family:inherit}
.dt .scrub{cursor:crosshair}
.dt .draw{stroke-dasharray:1;animation:draw 1.6s cubic-bezier(.5,0,.2,1) .3s both}
.dt .grp{background:var(--inner);border-radius:20px;padding:12px 12px 6px;margin-top:14px}
.dt .grp>small{display:block;font-size:11px;color:var(--mu);padding:0 4px 8px}
.dt .row{display:flex;align-items:center;gap:12px;padding:6px 4px;border-radius:14px;cursor:pointer;animation:slide .5s cubic-bezier(.2,.8,.2,1) both;animation-delay:calc(var(--r,0)*80ms + 300ms);transition:background .2s,transform .15s}
.dt .row:hover{background:var(--line);transform:translateX(4px)}
.dt .row.sel{background:var(--line);box-shadow:inset 3px 0 0 var(--ac)}
.dt .pic{width:48px;height:48px;border-radius:12px;display:grid;place-items:center;font-weight:700;font-size:16px;color:#fff;flex:none}
.dt .row .n{font-size:19px;font-weight:500;line-height:1.1}
.dt .row .d{font-size:12px;color:var(--mu)}
.dt .row .a{margin-left:auto;text-align:right;font-size:17px;font-weight:500}
.dt .row .a small{display:block;font-size:12px;color:var(--mu)}
.dt .up{color:var(--up)}.dt .dn{color:var(--dn)}
.dt .news{display:grid;grid-template-columns:minmax(0,.9fr) minmax(0,1.3fr);gap:16px;margin-top:20px}
.dt .box{background:var(--inner);border-radius:20px;padding:16px}
.dt .box h3{margin:0 0 10px;font-weight:500;font-size:18px}
.dt .fl{display:flex;align-items:center;gap:12px;padding:8px 0;animation:slide .5s both}
.dt .fl .pic{width:40px;height:40px;border-radius:50%}
.dt .fl b{font-weight:500;font-size:15px;display:flex;gap:6px;align-items:center}
.dt .fl small{display:block;font-size:12px;color:var(--mu)}
.dt .fl button{margin-left:auto;background:transparent;border:0;color:var(--tx);font:inherit;font-size:14px;padding:8px 14px;border-radius:99px;cursor:pointer;transition:background .2s}
.dt .fl button:hover{background:var(--line)}
.dt .fl button.on{background:var(--line);color:var(--mu)}
.dt .post{display:flex;gap:12px;margin-bottom:14px;animation:slide .5s both}
.dt .post .pic{width:40px;height:40px;border-radius:10px}
.dt .post p{margin:6px 0 0;color:var(--mu);font-size:14px;line-height:1.45}
.dt .post b{font-weight:500;font-size:17px;display:flex;gap:6px;align-items:center;flex-wrap:wrap}
.dt .post b small{font-weight:400;font-size:11px;color:var(--mu)}
.dt .gauge{margin:18px auto 0;max-width:300px;width:100%}
.dt .seg{stroke-dasharray:1;animation:draw .8s ease both;animation-delay:var(--d,0s);cursor:pointer;outline:none;transition:opacity .2s,stroke-width .2s}
.dt .seg:hover{opacity:1!important}
.dt .glabel{text-align:center;margin-top:6px}
.dt .glabel b{display:block;font-size:22px;font-weight:600;animation:pop .45s both}
.dt .glabel small{color:var(--mu);font-size:12px}
.dt #toast{position:fixed;left:50%;bottom:24px;transform:translateX(-50%);background:var(--chip);color:var(--chipt);padding:12px 20px;border-radius:99px;font-size:14px;font-weight:500;opacity:0;pointer-events:none;transition:opacity .25s,transform .35s cubic-bezier(.3,1.4,.5,1);z-index:20}
.dt #toast.show{opacity:1;transform:translate(-50%,0)}
.dt #toast{transform:translate(-50%,16px)}
.dt .side a{transition:background .2s,color .2s}
.dt .side a .ic{transition:transform .25s}
.dt .side a:hover .ic{transform:translateX(3px) scale(1.1)}
.dt button,.dt .upg,.dt .row,.dt .seg,.dt .bar{transition:transform .15s,background .2s,color .2s,border-color .2s,box-shadow .2s}
.dt button:active{transform:scale(.94)}
.dt .upg:hover{transform:translateY(-2px);box-shadow:0 10px 30px -10px #ff4a1c}
.dt .arrow:hover{transform:rotate(45deg)}
.dt .like{background:none;border:0;color:var(--mu);font:inherit;font-size:13px;padding:8px 0 0;cursor:pointer}
.dt .like span{display:inline-block}
.dt .like.on{color:#ff4a6e}
.dt .like.on span{animation:pop .45s both}
.dt .ringer{display:block;transform-origin:50% 10%;animation:ring .7s ease}
.dt .spin{display:block;animation:spin .6s cubic-bezier(.3,1.3,.5,1)}
.dt .bar{cursor:pointer;outline:none}
.dt .grow{transform-box:fill-box;transform-origin:bottom;animation:grow .9s cubic-bezier(.2,.9,.3,1.1) both;animation-delay:var(--d,0s);transition:opacity .2s,fill .2s}
.dt .fade{animation:fade .3s both}
.dt .row{animation-delay:calc(var(--r,0)*80ms + 300ms)}
.dt .card{background:linear-gradient(180deg,rgba(255,255,255,.025),transparent 40%),var(--card);transition:border-color .25s,transform .3s cubic-bezier(.2,.8,.2,1),box-shadow .3s}
.dt .card:hover{transform:translateY(-3px);box-shadow:0 18px 40px -22px rgba(255,74,28,.45)}
.dt .card h2{display:flex;align-items:center;gap:10px}
.dt .card h2::before{content:"";width:8px;height:8px;border-radius:50%;background:var(--ac);box-shadow:0 0 12px var(--ac)}
.dt .hero{background:radial-gradient(90% 140% at 100% 0%,rgba(255,74,28,.22),transparent 55%),radial-gradient(60% 100% at 0% 100%,rgba(124,75,255,.14),transparent 60%),var(--card)}
.dt .chips{display:flex;flex-wrap:wrap;gap:10px;margin-top:22px;position:relative;z-index:1}
.dt .chip{font-size:13px;font-weight:600;padding:8px 14px;border-radius:99px;background:var(--inner);border:1px solid var(--line);animation:pop .5s .6s both}
.dt .chip.up{color:var(--up)}.dt .chip.dn{color:var(--dn)}
.dt .charts{grid-template-columns:repeat(3,minmax(0,1fr))}
.dt .cbox{background:var(--inner);border-radius:22px;padding:14px 14px 8px;min-width:0;transition:transform .25s}
.dt .cbox:hover{transform:translateY(-2px)}
.dt .cap{display:flex;justify-content:space-between;align-items:baseline;gap:8px;padding:0 4px 4px}
.dt .cap b{font-weight:600;font-size:14px}.dt .cap span{font-size:11px;color:var(--mu);display:flex;align-items:center;gap:5px;white-space:nowrap}
.dt .cap i{display:inline-block;width:14px;height:4px;border-radius:4px;margin-left:6px}
.dt .cap i:first-child{margin-left:0}
@media (max-width:1400px){.dt .charts{grid-template-columns:1fr 1fr}.dt .charts .cbox:last-child{grid-column:1/-1}}
@keyframes rise{from{opacity:0;transform:translateY(26px) scale(.98)}}
@keyframes slide{from{opacity:0;transform:translateX(-18px)}}
@keyframes fade{from{opacity:0}}
@keyframes draw{from{stroke-dashoffset:1}to{stroke-dashoffset:0}}
@keyframes grow{from{transform:scaleY(0)}}
@keyframes float{50%{transform:translateY(-12px) rotate(2deg)}}
@keyframes pop{0%{transform:scale(.5);opacity:0}60%{transform:scale(1.25)}100%{transform:scale(1);opacity:1}}
@keyframes ring{20%{transform:rotate(18deg)}40%{transform:rotate(-16deg)}60%{transform:rotate(10deg)}80%{transform:rotate(-6deg)}}
@keyframes spin{from{transform:rotate(-180deg)}}
@media (prefers-reduced-motion:reduce){.dt *,.dt *::before,.dt *::after{animation:none!important;transition:none!important}}
@media (max-width:1180px){.dt .grid,.dt .bottom{grid-template-columns:1fr}.dt .big{font-size:64px}}
@media (max-width:900px){.dt{grid-template-columns:72px 1fr}.dt .side{padding:22px 10px;align-items:center}.dt .side a span,.dt .upg{display:none}.dt .side a{padding:13px}.dt .logo{font-size:0;padding-bottom:20px}.dt .logo b{font-size:26px}.dt .top{flex-wrap:wrap}.dt .news,.dt .charts{grid-template-columns:1fr}.dt .wallet{opacity:.35}}
@media (max-width:560px){.dt{grid-template-columns:60px 1fr}.dt .main{padding:18px 14px}.dt .big{font-size:46px}.dt .big small{font-size:24px;top:8px}.dt .card{padding:20px 18px}.dt .tools .tb:first-child{display:none}}
`;