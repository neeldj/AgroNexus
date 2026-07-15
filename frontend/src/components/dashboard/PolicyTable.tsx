import { useState } from 'react';

type Status = 'Accepted' | 'Cancelled' | 'Pending' | 'Active';

interface Policy {
  policyNumber: string;
  insured: string;
  stateCounty: string;
  crop: string;
  plan: string;
  level: string;
  optionsType: string;
  status: Status;
}

const POLICIES: Policy[] = [
  { policyNumber: '3452423', insured: 'Brent Danford Farms, LLC', stateCounty: 'AL - Houston', crop: 'Soybeans', plan: 'YP', level: '60%', optionsType: 'YA,YC', status: 'Accepted' },
  { policyNumber: '3452423', insured: 'Brent Danford Farms, LLC', stateCounty: 'AL - Houston', crop: 'Peanuts', plan: 'YP', level: '60%', optionsType: 'CP,EI,YA,YC EU', status: 'Accepted' },
  { policyNumber: '3452423', insured: 'Brent Danford Farms, LLC', stateCounty: 'AL - Houston', crop: 'Peanuts', plan: 'HIP-WI', level: '95% - 35% - 100%', optionsType: 'TS', status: 'Accepted' },
  { policyNumber: '3452423', insured: 'Brent Danford Farms, LLC', stateCounty: 'AL - Houston', crop: 'Cotton', plan: 'YP', level: '65%', optionsType: 'EI,YA,YC EU', status: 'Accepted' },
  { policyNumber: '3452423', insured: 'Brent Danford Farms, LLC', stateCounty: 'AL - Houston', crop: 'Cotton', plan: 'HIP-WI', level: '95% - 30% - 100%', optionsType: 'TS', status: 'Accepted' },
  { policyNumber: '3163265', insured: 'Bristow, Caleb L', stateCounty: 'AL - Henry', crop: 'Peanuts', plan: 'YP', level: '70%', optionsType: 'CP,YA,YC', status: 'Cancelled' },
  { policyNumber: '3163265', insured: 'Bristow, Caleb L', stateCounty: 'AL - Henry', crop: 'Peanuts', plan: 'YP', level: '70%', optionsType: 'CP,YA,YC', status: 'Cancelled' },
  { policyNumber: '4821099', insured: 'Adams Grain Partners LLC', stateCounty: 'NE - Adams', crop: 'Corn', plan: 'RP', level: '75%', optionsType: 'EI,YA', status: 'Active' },
  { policyNumber: '4821099', insured: 'Adams Grain Partners LLC', stateCounty: 'NE - Adams', crop: 'Soybeans', plan: 'RP', level: '70%', optionsType: 'EI', status: 'Active' },
  { policyNumber: '5034712', insured: 'Walker Family Trust', stateCounty: 'NE - Gage', crop: 'Corn', plan: 'YP', level: '65%', optionsType: 'YA,YC', status: 'Accepted' },
  { policyNumber: '5034712', insured: 'Walker Family Trust', stateCounty: 'NE - Gage', crop: 'Grain Sorghum', plan: 'YP', level: '60%', optionsType: 'YC', status: 'Accepted' },
  { policyNumber: '6110284', insured: 'Johnson & Sons Farms', stateCounty: 'NE - Cass', crop: 'Soybeans', plan: 'RP-HPE', level: '80%', optionsType: 'EI,YA,YC EU', status: 'Pending' },
  { policyNumber: '6110284', insured: 'Johnson & Sons Farms', stateCounty: 'NE - Cass', crop: 'Corn', plan: 'RP-HPE', level: '75%', optionsType: 'EI,YA', status: 'Pending' },
  { policyNumber: '7239015', insured: 'Prairie Wind LLC', stateCounty: 'KS - Phillips', crop: 'Wheat', plan: 'YP', level: '55%', optionsType: 'TS', status: 'Accepted' },
  { policyNumber: '7239015', insured: 'Prairie Wind LLC', stateCounty: 'KS - Phillips', crop: 'Corn', plan: 'YP', level: '60%', optionsType: 'YA', status: 'Accepted' },
  { policyNumber: '8305621', insured: 'Heartland Ag Co-op', stateCounty: 'IA - Polk', crop: 'Corn', plan: 'RP', level: '85%', optionsType: 'EI,YA,YC', status: 'Active' },
  { policyNumber: '8305621', insured: 'Heartland Ag Co-op', stateCounty: 'IA - Polk', crop: 'Soybeans', plan: 'RP', level: '80%', optionsType: 'EI,YC', status: 'Active' },
  { policyNumber: '9412837', insured: 'Midwest Cattle Ops Inc', stateCounty: 'NE - Platte', crop: 'Corn', plan: 'MPCI', level: '65%', optionsType: 'CP,YA', status: 'Accepted' },
  { policyNumber: '1024565', insured: '1024 Farms, Inc.', stateCounty: 'NE - Adams', crop: 'Corn', plan: 'RP', level: '70%', optionsType: 'EI,YA,YC', status: 'Accepted' },
  { policyNumber: '1024565', insured: '1024 Farms, Inc.', stateCounty: 'NE - Adams', crop: 'Grain Sorghum', plan: 'YP', level: '60%', optionsType: 'YC', status: 'Accepted' },
  { policyNumber: '1024565', insured: '1024 Farms, Inc.', stateCounty: 'NE - Adams', crop: 'Soybeans', plan: 'RP', level: '65%', optionsType: 'EI,YA', status: 'Accepted' },
  { policyNumber: '2198340', insured: 'Blue River Farms LLC', stateCounty: 'NE - Seward', crop: 'Corn', plan: 'YP', level: '75%', optionsType: 'YA,YC EU', status: 'Cancelled' },
  { policyNumber: '3301847', insured: 'Sandhill Ranch Co.', stateCounty: 'NE - Cherry', crop: 'Forage Production', plan: 'PRF', level: '90%', optionsType: 'TS', status: 'Active' },
];

const STATUS_CLASS: Record<Status, string> = {
  Accepted: 'accepted',
  Cancelled: 'cancelled',
  Pending: 'pending',
  Active: 'active',
};

const STATUS_DOT: Record<Status, string> = {
  Accepted: '●',
  Cancelled: '●',
  Pending: '●',
  Active: '●',
};

function formatLastUpdated() {
  const now = new Date();
  return now.toLocaleString('en-US', { month: 'short', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit' });
}

export function PolicyTable() {
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('All');

  const filtered = POLICIES.filter((p) => {
    const matchSearch =
      search === '' ||
      p.insured.toLowerCase().includes(search.toLowerCase()) ||
      p.policyNumber.includes(search) ||
      p.crop.toLowerCase().includes(search.toLowerCase());
    const matchStatus = statusFilter === 'All' || p.status === statusFilter;
    return matchSearch && matchStatus;
  });

  return (
    <div className="agri-table-panel agri-animate-table">
      {/* Meta row */}
      <div className="agri-table-meta">
        <div className="agri-table-meta-item">
          <span>Total Records</span>
          <span className="agri-table-meta-value">{POLICIES.length}</span>
        </div>
        <div style={{ width: 1, height: 14, background: '#e2e8f0' }} />
        <div className="agri-table-meta-item">
          <span>Last Updated</span>
          <span className="agri-table-meta-value">{formatLastUpdated()}</span>
        </div>
        <div style={{ width: 1, height: 14, background: '#e2e8f0' }} />
        <div className="agri-table-meta-item">
          <span>Reinsurance Year</span>
          <span className="agri-table-meta-value">2026</span>
        </div>
      </div>

      {/* Filter header */}
      <div className="agri-table-header">
        <div className="agri-agency-badge">
          📋 Agency: (010010) RTRTR, LLC dba Southeastern Ag Insurance
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginLeft: 'auto' }}>
          <input
            className="agri-table-search"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search insured / crop..."
          />
          <select
            className="agri-table-select"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
          >
            {['All', 'Accepted', 'Active', 'Pending', 'Cancelled'].map((s) => (
              <option key={s}>{s}</option>
            ))}
          </select>
          <button className="agri-filter-btn">⚙ Filter</button>
        </div>
      </div>

      {/* Table */}
      <div className="agri-table-wrap">
        <table className="agri-table">
          <thead>
            <tr>
              <th>Insured</th>
              <th>Policy Number</th>
              <th>State – County</th>
              <th>Crop</th>
              <th>Plan</th>
              <th>Level</th>
              <th>Options / Type</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {filtered.map((p, i) => (
              <tr key={i}>
                <td>
                  <span className="agri-name-link">{p.insured}</span>
                </td>
                <td style={{ fontVariantNumeric: 'tabular-nums', color: '#475569' }}>{p.policyNumber}</td>
                <td>{p.stateCounty}</td>
                <td style={{ fontWeight: 500 }}>{p.crop}</td>
                <td>
                  <span style={{ background: '#f1f5f9', borderRadius: 4, padding: '2px 6px', fontSize: 11, fontWeight: 600, color: '#334155' }}>
                    {p.plan}
                  </span>
                </td>
                <td>{p.level}</td>
                <td style={{ color: '#64748b', fontSize: 11 }}>{p.optionsType}</td>
                <td>
                  <span className={`agri-status ${STATUS_CLASS[p.status]}`}>
                    {STATUS_DOT[p.status]} {p.status}
                  </span>
                </td>
              </tr>
            ))}
            {filtered.length === 0 && (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', color: '#94a3b8', padding: '28px 20px', fontWeight: 500 }}>
                  No policies match the current filter.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Footer */}
      <div className="agri-table-footer">
        <span>Showing <strong style={{ color: '#334155' }}>{filtered.length}</strong> of <strong style={{ color: '#334155' }}>{POLICIES.length}</strong> policies</span>
        <span>Reinsurance Year: 2026</span>
      </div>
    </div>
  );
}
