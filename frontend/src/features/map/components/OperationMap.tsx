import {
  MapContainer,
  TileLayer,
  CircleMarker,
  Tooltip,
  Polyline,
  Popup,
  useMap,
} from 'react-leaflet';
import { useEffect } from 'react';
import type { Technician } from '../../technicians/types';
import type { Job } from '../../jobs/types';
import type { Assignment } from '../../assignments/types';
import { color, short } from '../../../shared/status';
import { Panel } from '../../../shared/Panel';

function Fit({ points }: { points: [number, number][] }) {
  const map = useMap();
  const key = JSON.stringify(points);
  useEffect(() => {
    const p = JSON.parse(key) as [number, number][];
    if (p.length) map.fitBounds(p, { padding: [35, 35], maxZoom: 13 });
  }, [key, map]);

  return null;
}

export function OperationMap({
  technicians,
  jobs,
  assignments,
}: {
  technicians: Technician[];
  jobs: Job[];
  assignments: Assignment[];
}) {
  const active = assignments.filter((a) => a.released_at === null);
  const visibleJobs = jobs.filter((j) => !['COMPLETED', 'CANCELLED'].includes(j.status));

  return (
    <Panel title="Operations map">
      <div className="flex flex-wrap gap-4 px-4 py-3 text-xs text-slate-300">
        {['AVAILABLE', 'BUSY', 'UNAVAILABLE'].map((s) => (
          <span key={s}>
            <span style={{ color: color(s) }}>● </span>
            {s}
          </span>
        ))}
        <span className="text-amber-400">◆ Job</span>
        <span>┄ Assignment</span>
      </div>
      <MapContainer
        center={[40.4168, -3.7038]}
        zoom={12}
        className="h-[420px] w-full bg-slate-900"
        scrollWheelZoom={false}
      >
        <TileLayer
          url="https://tile.openstreetmap.org/{z}/{x}/{y}.png"
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
        />
        <Fit points={[...technicians, ...visibleJobs].map((p) => [p.latitude, p.longitude])} />
        {active.map((a) => {
          const t = technicians.find((t) => t.id === a.technician_id);
          const j = jobs.find((j) => j.id === a.job_id);

          return t && j ? (
            <Polyline
              key={a.id}
              positions={[
                [t.latitude, t.longitude],
                [j.latitude, j.longitude],
              ]}
              pathOptions={{ color: '#60a5fa', dashArray: '5 7', weight: 2, opacity: 0.8 }}
            />
          ) : null;
        })}
        {technicians.map((t) => (
          <CircleMarker
            key={t.id}
            center={[t.latitude, t.longitude]}
            radius={9}
            pathOptions={{ color: color(t.status), fillColor: color(t.status), fillOpacity: 0.85 }}
          >
            <Tooltip permanent direction="top" className="map-label">
              {short(t.id)}
            </Tooltip>
            <Popup>
              {t.name} · {t.status}
            </Popup>
          </CircleMarker>
        ))}
        {visibleJobs.map((j) => (
          <CircleMarker
            key={j.id}
            center={[j.latitude, j.longitude]}
            radius={10}
            pathOptions={{ color: '#f59e0b', fillColor: '#f59e0b', fillOpacity: 0.9 }}
          >
            <Tooltip permanent direction="bottom" className="map-label">
              ◆ {short(j.id)}
            </Tooltip>
            <Popup>
              {short(j.id)} · {j.status} · {j.required_technicians} technicians
            </Popup>
          </CircleMarker>
        ))}
      </MapContainer>
    </Panel>
  );
}
