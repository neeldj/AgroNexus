import { useEffect, useState } from 'react';

function useCountUp(end: number, duration = 1800, delay = 0) {
  const [value, setValue] = useState(0);

  useEffect(() => {
    let start: number | null = null;
    let rafId: number;

    const timer = setTimeout(() => {
      const step = (timestamp: number) => {
        if (!start) start = timestamp;
        const progress = Math.min((timestamp - start) / duration, 1);
        // Ease out cubic
        const eased = 1 - Math.pow(1 - progress, 3);
        setValue(Math.floor(eased * end));
        if (progress < 1) {
          rafId = requestAnimationFrame(step);
        } else {
          setValue(end);
        }
      };
      rafId = requestAnimationFrame(step);
    }, delay);

    return () => {
      clearTimeout(timer);
      cancelAnimationFrame(rafId);
    };
  }, [end, duration, delay]);

  return value;
}

interface StatConfig {
  label: string;
  rawValue: number;
  prefix?: string;
  suffix?: string;
  formatFn?: (v: number) => string;
  sub: string;
  accent: string;
  trend: string;
  trendDir: 'up' | 'neutral' | 'down';
  delay: number;
}

const STATS: StatConfig[] = [
  {
    label: 'Total Policies',
    rawValue: 606005,
    formatFn: (v) => v.toLocaleString(),
    sub: 'All reinsurance years',
    accent: '',
    trend: '+12.4% from last year',
    trendDir: 'up',
    delay: 80,
  },
  {
    label: 'Active Policies',
    rawValue: 218,
    sub: 'Filtered view',
    accent: 'blue-accent',
    trend: '+3.2% growth',
    trendDir: 'up',
    delay: 160,
  },
  {
    label: 'Total Premium',
    rawValue: 42,
    prefix: '$',
    suffix: 'M',
    formatFn: (v) => (v / 10).toFixed(1),
    sub: 'YTD 2026',
    accent: 'red-accent',
    trend: '+8.1% vs prior YTD',
    trendDir: 'up',
    delay: 240,
  },
  {
    label: 'Claims Pending',
    rawValue: 37,
    sub: 'Awaiting review',
    accent: 'orange-accent',
    trend: 'Stable',
    trendDir: 'neutral',
    delay: 320,
  },
];

function StatCard({ stat }: { stat: StatConfig }) {
  const counted = useCountUp(stat.rawValue, 1600, stat.delay);

  let displayValue: string;
  if (stat.formatFn) {
    displayValue = stat.formatFn(counted);
  } else {
    displayValue = counted.toLocaleString();
  }

  const trendIcon = stat.trendDir === 'up' ? '↑' : stat.trendDir === 'down' ? '↓' : '—';

  return (
    <div className={`agri-stat-card ${stat.accent}`}>
      <div className="agri-stat-label">{stat.label}</div>
      <div className="agri-stat-value">
        {stat.prefix ?? ''}{displayValue}{stat.suffix ?? ''}
      </div>
      <div className="agri-stat-sub">{stat.sub}</div>
      <div className={`agri-stat-trend ${stat.trendDir}`}>
        {trendIcon} {stat.trend}
      </div>
    </div>
  );
}

export function DashboardStats() {
  return (
    <div className="agri-stats-row agri-animate-stats">
      {STATS.map((s) => (
        <StatCard key={s.label} stat={s} />
      ))}
    </div>
  );
}
