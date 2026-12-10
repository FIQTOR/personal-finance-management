import { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
    Chart as ChartJS,
    CategoryScale,
    LinearScale,
    PointElement,
    LineElement,
    BarElement,
    Title,
    Tooltip,
    Legend
} from 'chart.js';
import { Line, Bar } from 'react-chartjs-2';
import apiClient from '@/services/apiClient';
import AppConfig from '@/config/AppConfig';
import { useNotification } from '@/context/useNotification';
import { getErrorMessage } from '@/utils/error';
import {
    TbArrowUpRight,
    TbBell,
    TbSettings,
    TbDots,
    TbPlus
} from 'react-icons/tb';

ChartJS.register(
    CategoryScale,
    LinearScale,
    PointElement,
    LineElement,
    BarElement,
    Title,
    Tooltip,
    Legend
);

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

interface Activity {
    id: number;
    activity_type: string;
    description?: string;
    created_at?: string;
    user?: { name?: string };
}

const fmtMoney = (v: number) =>
    v.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export default function Dashboard() {

    const { notify } = useNotification();
    const navigate = useNavigate();
    const [analytics, setAnalytics] = useState<DashboardAnalytics | null>(null);
    const [transactions, setTransactions] = useState<Transaction[]>([]);
    const [loading, setLoading] = useState(true);
    const [bellOpen, setBellOpen] = useState(false);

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
    const totalIncome = summary.totalIncome || 0;
    const totalExpense = summary.totalExpense || 0;
    const budgetUsage = summary.budgetUsagePercent || 0;

    // Line chart (market overview) — income & expense trends
    const lineData = {
        labels: monthlyTrends.map((t) => t.month),
        datasets: [
            {
                label: 'Income',
                data: monthlyTrends.map((t) => t.income),
                borderColor: '#a855f7',
                backgroundColor: 'rgba(168,85,247,0.15)',
                tension: 0.4,
                pointRadius: 3,
                pointBackgroundColor: '#a855f7'
            },
            {
                label: 'Expense',
                data: monthlyTrends.map((t) => t.expense),
                borderColor: '#3b82f6',
                backgroundColor: 'rgba(59,130,246,0.15)',
                tension: 0.4,
                pointRadius: 3,
                pointBackgroundColor: '#3b82f6'
            },
            {
                label: 'Net',
                data: monthlyTrends.map((t) => t.income - t.expense),
                borderColor: '#22c55e',
                backgroundColor: 'rgba(34,197,94,0.15)',
                tension: 0.4,
                pointRadius: 3,
                pointBackgroundColor: '#22c55e'
            }
        ]
    };

    const lineOptions = {
        responsive: true,
        maintainAspectRatio: false,
        plugins: { legend: { display: false } },
        scales: {
            x: { ticks: { color: '#6b7280', font: { size: 10 } }, grid: { display: false } },
            y: {
                ticks: {
                    color: '#6b7280',
                    font: { size: 10 },
                    callback: (v: number | string) => `$${Number(v)}k`
                },
                grid: { color: 'rgba(255,255,255,0.05)' }
            }
        }
    };

    // Bar chart
    const barData = {
        labels: monthlyTrends.map((t) => t.month),
        datasets: [
            {
                data: monthlyTrends.map((t) => t.expense),
                backgroundColor: ['#ef4444', '#f97316', '#eab308', '#22c55e', '#a855f7', '#6366f1', '#ec4899', '#64748b'],
                borderRadius: 6,
                borderSkipped: false
            }
        ]
    };
    const barOptions = {
        responsive: true,
        maintainAspectRatio: false,
        plugins: { legend: { display: false } },
        scales: {
            x: { ticks: { color: '#6b7280', font: { size: 10 } }, grid: { display: false } },
            y: { display: false }
        }
    };

    // Group transactions by date (simple: use first 10)
    const recentTx = transactions.slice(0, 8);

    // Risk: map budget usage to needle angle (0-180)
    const riskAngle = Math.min(180, Math.max(0, budgetUsage * 1.8));

    if (loading) {
        return (
            <div className="min-h-screen bg-[#111111] flex items-center justify-center text-gray-400">
                Loading dashboard...
            </div>
        );
    }

    return (
        <div className="min-h-screen bg-[#111111] text-white">
            {/* Top Nav */}
            <header className="flex items-center justify-between px-6 py-4">
                <div className="text-xl font-bold">Datara</div>
                <nav className="bg-[#181b1e] rounded-full px-2 py-1 flex items-center gap-1">
                    {[
                        { label: 'Dashboard', to: '/panel/dashboard' },
                        { label: 'Transactions', to: '/panel/finance/transactions' },
                        { label: 'Budgets', to: '/panel/finance/budgets' },
                        { label: 'Goals', to: '/panel/finance/goals' },
                        { label: 'Recurring', to: '/panel/finance/recurring' },
                    ].map((tab) => (
                        <button
                            key={tab.label}
                            onClick={() => navigate(tab.to)}
                            className={`px-4 py-1.5 rounded-full text-sm font-medium transition ${
                                tab.label === 'Dashboard'
                                    ? 'bg-[#ff5c28] text-white'
                                    : 'text-gray-400 hover:text-white'
                            }`}
                        >
                            {tab.label}
                        </button>
                    ))}
                </nav>
                <div className="flex items-center gap-3">
                    <button onClick={() => navigate('/settings')} className="w-9 h-9 rounded-full bg-[#181b1e] flex items-center justify-center text-gray-300 hover:text-white">
                        <TbSettings size={16} />
                    </button>
                    <div className="relative">
                        <button onClick={() => setBellOpen((v) => !v)} className="w-9 h-9 rounded-full bg-[#181b1e] flex items-center justify-center text-gray-300 hover:text-white">
                            <TbBell size={16} />
                        </button>
                        {bellOpen && (
                            <div className="absolute right-0 mt-2 w-72 bg-[#1f2327] rounded-xl shadow-lg border border-white/10 z-50 p-3 max-h-80 overflow-auto">
                                <p className="text-xs font-semibold text-gray-400 mb-2">Notifications</p>
                                {(analytics?.recentActivities || []).length === 0 ? (
                                    <p className="text-xs text-gray-500">No recent activity.</p>
                                ) : (
                                    (analytics?.recentActivities || []).map((a: Activity) => (
                                        <div key={a.id} className="py-2 border-b border-white/5 last:border-0">
                                            <p className="text-xs text-white">{a.activity_type}</p>
                                            <p className="text-[10px] text-gray-400">{a.description || ''}</p>
                                        </div>
                                    ))
                                )}
                            </div>
                        )}
                    </div>
                    <div className="w-9 h-9 rounded-full bg-[#181b1e] flex items-center justify-center text-sm font-semibold">
                        WG
                    </div>
                </div>
            </header>

            <main className="px-6 pb-8">
                <div className="bg-[#181b1e] rounded-3xl p-6">
                    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                        {/* Left column */}
                        <div className="lg:col-span-2 space-y-6">
                            {/* Total Portfolio Value */}
                            <div className="bg-[#1f2327] rounded-2xl p-6 flex items-center justify-between">
                                <div>
                                    <p className="text-xs text-gray-400 mb-2">Total Portfolio Value</p>
                                    <p className="text-3xl font-bold">${fmtMoney(netBalance)}</p>
                                </div>
                                <div className="w-24 h-24 rounded-2xl bg-gradient-to-br from-orange-500 via-purple-500 to-blue-500 flex items-center justify-center text-3xl">
                                    💼
                                </div>
                            </div>

                            {/* Market Overview */}
                            <div className="bg-[#1f2327] rounded-2xl p-6">
                                <div className="flex items-center justify-between mb-4">
                                    <h3 className="font-semibold">Market overview</h3>
                                    <button onClick={() => navigate('/panel/finance/transactions')} className="w-8 h-8 rounded-full bg-[#2a2f34] flex items-center justify-center text-gray-300">
                                        <TbArrowUpRight size={14} />
                                    </button>
                                </div>
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    <div>
                                        <div className="flex items-center gap-2 mb-2">
                                            <span className="text-xs px-2 py-0.5 rounded-full bg-green-500/20 text-green-400">
                                                +{(totalIncome > 0 ? ((totalIncome - totalExpense) / totalIncome) * 100 : 0).toFixed(1)}% ▲
                                            </span>
                                        </div>
                                        <div className="h-48">
                                            <Line data={lineData} options={lineOptions as any} />
                                        </div>
                                    </div>
                                    <div>
                                        <div className="flex justify-end mb-2">
                                            <span className="text-xs px-2 py-0.5 rounded-full bg-black text-white">
                                                +{budgetUsage.toFixed(1)}%
                                            </span>
                                        </div>
                                        <div className="h-48">
                                            <Bar data={barData} options={barOptions as any} />
                                        </div>
                                    </div>
                                </div>
                            </div>

                            {/* News Feed */}
                            <div className="bg-[#1f2327] rounded-2xl p-6">
                                <div className="flex items-center justify-between mb-4">
                                    <h3 className="font-semibold">News feed</h3>
                                    <button onClick={() => navigate('/panel/finance/transactions')} className="w-8 h-8 rounded-full bg-[#2a2f34] flex items-center justify-center text-gray-300">
                                        <TbArrowUpRight size={14} />
                                    </button>
                                </div>
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    {/* You might like */}
                                    <div>
                                        <p className="text-sm font-medium mb-3">You might like</p>
                                        <div className="space-y-3">
                                            {[
                                                { name: 'Gena Milo', handle: '@genamilo001' },
                                                { name: 'Samantha Bowl', handle: '@sambowow' },
                                                { name: 'Andrew Lee', handle: '@leedrew' }
                                            ].map((u) => (
                                                <div key={u.handle} className="flex items-center justify-between">
                                                    <div className="flex items-center gap-3">
                                                        <div className="w-9 h-9 rounded-full bg-[#2a2f34]" />
                                                        <div>
                                                            <p className="text-sm font-medium flex items-center gap-1">
                                                                {u.name}
                                                                <span className="text-blue-400 text-xs">✓</span>
                                                            </p>
                                                            <p className="text-xs text-gray-400">{u.handle}</p>
                                                        </div>
                                                    </div>
                                                    <button onClick={() => notify(`Followed ${u.name}`, 'success')} className="text-xs px-3 py-1 rounded-full bg-[#2a2f34] text-white hover:bg-[#3a3f44]">
                                                        Follow
                                                    </button>
                                                </div>
                                            ))}
                                        </div>
                                    </div>
                                    {/* Posts */}
                                    <div className="space-y-4">
                                        <div className="bg-[#181b1e] rounded-xl p-4">
                                            <div className="flex items-center justify-between mb-2">
                                                <div className="flex items-center gap-2">
                                                    <div className="w-8 h-8 rounded-full bg-[#2a2f34]" />
                                                    <div>
                                                        <p className="text-sm font-medium flex items-center gap-1">
                                                            John Snow <span className="text-blue-400 text-xs">✓</span>
                                                        </p>
                                                        <p className="text-[10px] text-gray-400">@JohnSnow123 • May 20, 2025</p>
                                                    </div>
                                                </div>
                                                <TbDots className="text-gray-400" />
                                            </div>
                                            <p className="text-xs text-gray-300 leading-relaxed">
                                                Everyone can benefit from financial products that generate $10,000 a month. However, many are unaware of the steps to achieve this. Want to see a strategy to transition from $0 to $10,000 monthly income.
                                            </p>
                                        </div>
                                        <div className="bg-[#181b1e] rounded-xl p-4">
                                            <div className="flex items-center justify-between mb-2">
                                                <div className="flex items-center gap-2">
                                                    <div className="w-8 h-8 rounded-full bg-[#2a2f34]" />
                                                    <div>
                                                        <p className="text-sm font-medium flex items-center gap-1">
                                                            Vera Cursera <span className="text-blue-400 text-xs">✓</span>
                                                        </p>
                                                        <p className="text-[10px] text-gray-400">@VeraCursera • May 22, 2025</p>
                                                    </div>
                                                </div>
                                                <TbDots className="text-gray-400" />
                                            </div>
                                            <p className="text-xs text-gray-300 leading-relaxed">
                                                Unlocking the potential of financial products can lead to impressive growth opportunities.
                                            </p>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>

                        {/* Right column */}
                        <div className="space-y-6">
                            {/* Recent Transactions */}
                            <div className="bg-[#1f2327] rounded-2xl p-6">
                                <div className="flex items-center justify-between mb-4">
                                    <h3 className="font-semibold">Recent transactions</h3>
                                    <button onClick={() => navigate('/panel/finance/transactions')} className="w-8 h-8 rounded-full bg-[#2a2f34] flex items-center justify-center text-gray-300">
                                        <TbArrowUpRight size={14} />
                                    </button>
                                </div>
                                <div className="space-y-4">
                                    {recentTx.length === 0 ? (
                                        <p className="text-xs text-gray-400">No transactions yet.</p>
                                    ) : (
                                        recentTx.map((tx) => {
                                            const isIncome = tx.type === 'income';
                                            return (
                                                <div key={tx.id} className="flex items-center justify-between">
                                                    <div className="flex items-center gap-3">
                                                        <div className="w-9 h-9 rounded-full bg-[#2a2f34]" />
                                                        <div>
                                                            <p className="text-sm font-medium">{tx.category?.name || 'Transaction'}</p>
                                                            <p className="text-[10px] text-gray-400">
                                                                {tx.date ? new Date(tx.date).toLocaleDateString() : ''}
                                                            </p>
                                                        </div>
                                                    </div>
                                                    <div className="text-right">
                                                        <p className={`text-sm font-semibold ${isIncome ? 'text-green-400' : 'text-red-400'}`}>
                                                            {isIncome ? '+' : '-'} {Number(tx.amount).toFixed(2)} {tx.currency || ''}
                                                        </p>
                                                        <p className="text-[10px] text-gray-500">fee -$2.50</p>
                                                    </div>
                                                </div>
                                            );
                                        })
                                    )}
                                </div>
                            </div>

                            {/* Risk Analysis */}
                            <div className="bg-[#1f2327] rounded-2xl p-6">
                                <div className="flex items-center justify-between mb-4">
                                    <h3 className="font-semibold">Risk analysis</h3>
                                    <button onClick={() => navigate('/panel/finance/budgets')} className="w-8 h-8 rounded-full bg-[#2a2f34] flex items-center justify-center text-gray-300">
                                        <TbArrowUpRight size={14} />
                                    </button>
                                </div>
                                <div className="flex items-center justify-center py-4">
                                    <svg viewBox="0 0 200 120" className="w-full max-w-[220px]">
                                        {/* semi-circle segments */}
                                        <path d="M20,100 A80,80 0 0,1 180,100" fill="none" stroke="#ef4444" strokeWidth="14" strokeDasharray="40 500" />
                                        <path d="M20,100 A80,80 0 0,1 180,100" fill="none" stroke="#f97316" strokeWidth="14" strokeDasharray="40 500" strokeDashoffset="-40" />
                                        <path d="M20,100 A80,80 0 0,1 180,100" fill="none" stroke="#eab308" strokeWidth="14" strokeDasharray="40 500" strokeDashoffset="-80" />
                                        <path d="M20,100 A80,80 0 0,1 180,100" fill="none" stroke="#22c55e" strokeWidth="14" strokeDasharray="40 500" strokeDashoffset="-120" />
                                        <path d="M20,100 A80,80 0 0,1 180,100" fill="none" stroke="#a855f7" strokeWidth="14" strokeDasharray="40 500" strokeDashoffset="-160" />
                                        {/* needle */}
                                        <g transform={`rotate(${riskAngle - 90} 100 100)`}>
                                            <line x1="100" y1="100" x2="100" y2="30" stroke="#111" strokeWidth="3" strokeLinecap="round" />
                                            <circle cx="100" cy="100" r="6" fill="#111" />
                                        </g>
                                    </svg>
                                </div>
                                <p className="text-center text-xs text-gray-400">
                                    Budget usage: {budgetUsage.toFixed(1)}%
                                </p>
                            </div>

                            {/* Quick add */}
                            <button onClick={() => navigate('/panel/finance/transactions')} className="w-full py-3 rounded-2xl bg-[#ff5c28] text-white font-semibold flex items-center justify-center gap-2 hover:bg-[#e54f1f] transition">
                                <TbPlus size={16} /> Add transaction
                            </button>
                        </div>
                    </div>
                </div>
            </main>
        </div>
    );
}
