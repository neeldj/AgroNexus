import { useState } from 'react';
import {
  PieChart,
  Pie,
  Cell,
  Tooltip,
  Legend,
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  ResponsiveContainer,
  LabelList,
} from 'recharts';

// ─── Color palette ────────────────────────────────────────────────
const COLORS = {
  emerald: '#059669',
  amber: '#f59e0b',
  blue: '#2272d4',
  red: '#dc2626',
};

const ALL_DATA = [
  { name: 'Policies', value: 594000, color: COLORS.blue },
  { name: 'Estimates & Binders', value: 8200, color: COLORS.emerald },
  { name: 'Cancellations', value: 2305, color: COLORS.red },
  { name: 'Open Changes', value: 1500, color: COLORS.amber },
];

const FILTERED_DATA = [
  { name: 'Policies', value: 197, color: COLORS.blue },
  { name: 'Estimates & Binders', value: 12, color: COLORS.emerald },
  { name: 'Cancellations', value: 6, color: COLORS.red },
  { name: 'Open Changes', value: 3, color: COLORS.amber },
];

const BAR_DATA = [
  { district: 'Adams', count: 3200 },
  { district: 'Gage', count: 2750 },
  { district: 'Cass', count: 2100 },
  { district: 'Dodge', count: 1950 },
  { district: 'Platte', count: 1700 },
  { district: 'Butler', count: 1400 },
  { district: 'Saunders', count: 1200 },
  { district: 'Seward', count: 980 },
];

// ─── Custom tooltip ───────────────────────────────────────────────
function DonutTooltip({ active, payload }: any) {
  if (active && payload && payload.length) {
    const { name, value } = payload[0];
    return (
      <div style={{
        background: '#fff',
        border: '1px solid #e2e8f0',
        borderRadius: 8,
        padding: '8px 12px',
        boxShadow: '0 4px 12px rgba(15,23,42,0.1)',
        fontSize: 12,
        fontFamily: 'Inter, Segoe UI, system-ui, sans-serif',
      }}>
        <div style={{ fontWeight: 700, color: '#1e293b', marginBottom: 2 }}>{name}</div>
        <div style={{ color: '#64748b' }}>{value.toLocaleString()}</div>
      </div>
    );
  }
  return null;
}

function BarTooltip({ active, payload, label }: any) {
  if (active && payload && payload.length) {
    return (
      <div style={{
        background: '#fff',
        border: '1px solid #e2e8f0',
        borderRadius: 8,
        padding: '8px 12px',
        boxShadow: '0 4px 12px rgba(15,23,42,0.1)',
        fontSize: 12,
        fontFamily: 'Inter, Segoe UI, system-ui, sans-serif',
      }}>
        <div style={{ fontWeight: 700, color: '#1e293b', marginBottom: 2 }}>{label}</div>
        <div style={{ color: '#2272d4', fontWeight: 600 }}>{payload[0].value.toLocaleString()} policies</div>
      </div>
    );
  }
  return null;
}

// ─── Center label in donut ────────────────────────────────────────
function DonutCenter({ cx, cy, total, label }: { cx: number; cy: number; total: number; label: string }) {
  return (
    <g>
      <text x={cx} y={cy - 6} textAnchor="middle" dominantBaseline="middle" style={{ fontSize: 16, fontWeight: 800, fill: '#0f172a', fontFamily: 'Inter, sans-serif' }}>
        {total >= 1000 ? (total / 1000).toFixed(0) + 'K' : total}
      </text>
      <text x={cx} y={cy + 14} textAnchor="middle" dominantBaseline="middle" style={{ fontSize: 10, fill: '#94a3b8', fontFamily: 'Inter, sans-serif', fontWeight: 500 }}>
        {label}
      </text>
    </g>
  );
}

// ─── Custom legend ────────────────────────────────────────────────
function renderLegend(props: any) {
  const { payload } = props;
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 5, marginTop: 4 }}>
      {payload.map((entry: any) => (
        <div key={entry.value} style={{ display: 'flex', alignItems: 'center', gap: 7, fontSize: 11, color: '#475569', fontWeight: 500, fontFamily: 'Inter, sans-serif' }}>
          <div style={{ width: 8, height: 8, borderRadius: '50%', background: entry.color, flexShrink: 0 }} />
          {entry.value}
        </div>
      ))}
    </div>
  );
}

// ─── Main export ─────────────────────────────────────────────────
export function DashboardCharts() {
  const [visible, setVisible] = useState(true);

  return (
    <div className="agri-charts-panel agri-animate-charts">
      <div className="agri-charts-header">
        <h2>Policy Overview</h2>
        <button className="agri-btn-outline">
          <span style={{ fontSize: 13 }}>↓</span> Export
        </button>
        <button className="agri-btn-primary" onClick={() => setVisible((v) => !v)}>
          {visible ? 'Hide Charts' : 'Show Charts'}
        </button>
      </div>

      {visible && (
        <div className="agri-charts-body">
          {/* All Policies Donut */}
          <div className="agri-chart-cell">
            <div className="agri-chart-title">All Policies</div>
            <ResponsiveContainer width="100%" height={200}>
              <PieChart>
                <Pie
                  data={ALL_DATA}
                  cx="50%"
                  cy="50%"
                  innerRadius={52}
                  outerRadius={76}
                  paddingAngle={2}
                  dataKey="value"
                  animationBegin={100}
                  animationDuration={900}
                >
                  {ALL_DATA.map((entry) => (
                    <Cell key={entry.name} fill={entry.color} stroke="none" />
                  ))}
                  <DonutCenter cx={0} cy={0} total={606005} label="Total" />
                </Pie>
                <Tooltip content={<DonutTooltip />} />
                <Legend content={renderLegend} layout="vertical" align="right" verticalAlign="middle" />
              </PieChart>
            </ResponsiveContainer>
          </div>

          {/* Filtered Policies Donut */}
          <div className="agri-chart-cell">
            <div className="agri-chart-title">Filtered Policies</div>
            <ResponsiveContainer width="100%" height={200}>
              <PieChart>
                <Pie
                  data={FILTERED_DATA}
                  cx="50%"
                  cy="50%"
                  innerRadius={52}
                  outerRadius={76}
                  paddingAngle={2}
                  dataKey="value"
                  animationBegin={200}
                  animationDuration={900}
                >
                  {FILTERED_DATA.map((entry) => (
                    <Cell key={entry.name} fill={entry.color} stroke="none" />
                  ))}
                  <DonutCenter cx={0} cy={0} total={218} label="Filtered" />
                </Pie>
                <Tooltip content={<DonutTooltip />} />
                <Legend content={renderLegend} layout="vertical" align="right" verticalAlign="middle" />
              </PieChart>
            </ResponsiveContainer>
          </div>

          {/* District Bar Chart */}
          <div className="agri-chart-cell">
            <div className="agri-chart-title">Policies by District</div>
            <ResponsiveContainer width="100%" height={200}>
              <BarChart data={BAR_DATA} margin={{ top: 4, right: 4, left: -20, bottom: 0 }} barSize={18}>
                <defs>
                  <linearGradient id="barGradient" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="#2272d4" stopOpacity={1} />
                    <stop offset="100%" stopColor="#1e4080" stopOpacity={0.9} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#f1f5f9" vertical={false} />
                <XAxis
                  dataKey="district"
                  tick={{ fontSize: 9, fill: '#94a3b8', fontFamily: 'Inter, sans-serif', fontWeight: 500 }}
                  axisLine={false}
                  tickLine={false}
                />
                <YAxis
                  tick={{ fontSize: 9, fill: '#94a3b8', fontFamily: 'Inter, sans-serif' }}
                  axisLine={false}
                  tickLine={false}
                  tickFormatter={(v) => `${(v / 1000).toFixed(0)}K`}
                />
                <Tooltip content={<BarTooltip />} cursor={{ fill: 'rgba(34, 114, 212, 0.06)' }} />
                <Bar
                  dataKey="count"
                  fill="url(#barGradient)"
                  radius={[3, 3, 0, 0]}
                  animationBegin={300}
                  animationDuration={900}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      )}
    </div>
  );
}
