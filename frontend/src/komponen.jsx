// Komponen kecil yang dipakai berulang di beberapa halaman.
import { useEffect, useRef } from 'react'
import { Link } from 'react-router-dom'

// ---------- Ikon (garis sederhana, gaya Tabler Icons) ----------
const PATH_IKON = {
  check: 'M5 12l5 5l10 -10',
  caution: 'M12 9v4 M12 17h.01 M10.36 3.6l-8.2 14.2a1.9 1.9 0 0 0 1.64 2.85h16.4a1.9 1.9 0 0 0 1.64 -2.85l-8.2 -14.2a1.9 1.9 0 0 0 -3.28 0z',
  critical: 'M12 8v4 M12 16h.01 M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0',
  clock: 'M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0 M12 7v5l3 3',
  info: 'M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0 M12 8h.01 M11 12h1v4h1',
}

export function Ikon({ nama, ukuran = 16 }) {
  return (
    <svg width={ukuran} height={ukuran} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={PATH_IKON[nama]} />
    </svg>
  )
}

// ---------- Status: selalu ikon + kata, bukan hanya warna ----------
const STATUS = {
  // status laporan
  pending: { label: 'Menunggu tinjauan', nada: 'provisional', ikon: 'clock' },
  approved: { label: 'Disetujui', nada: 'positive', ikon: 'check' },
  rejected: { label: 'Ditolak', nada: 'critical', ikon: 'critical' },
  // status pemeriksaan URL. "Selesai" sengaja netral (tanpa hijau) agar tidak terbaca "aman".
  scan_pending: { label: 'Sedang dianalisis', nada: 'provisional', ikon: 'clock' },
  scan_completed: { label: 'Selesai', nada: 'netral', ikon: 'check' },
  scan_failed: { label: 'Gagal', nada: 'critical', ikon: 'critical' },
}

export function StatusBadge({ status }) {
  const s = STATUS[status] || { label: status, nada: 'netral', ikon: 'info' }
  return (
    <span className={`badge badge-${s.nada}`}>
      <Ikon nama={s.ikon} ukuran={14} /> {s.label}
    </span>
  )
}

// ---------- Notice: pesan untuk halaman ini ----------
const IKON_NADA = { positive: 'check', caution: 'caution', critical: 'critical', provisional: 'clock', netral: 'info' }

export function Notice({ nada = 'netral', children }) {
  return (
    <div className={`notice notice-${nada}`} role={nada === 'critical' ? 'alert' : undefined}>
      <Ikon nama={IKON_NADA[nada]} ukuran={20} />
      <div>{children}</div>
    </div>
  )
}

export function PesanError({ error }) {
  if (!error) return null
  return <Notice nada="critical">{error.message || String(error)}</Notice>
}

// ---------- Field form: label di atas, error di bawah ----------
export function Field({ label, hint, error, htmlFor, children }) {
  return (
    <div className="field">
      <label htmlFor={htmlFor}>{label}</label>
      {hint && <div className="hint">{hint}</div>}
      {children}
      {error && (
        <div className="error">
          <Ikon nama="critical" /> {error}
        </div>
      )}
    </div>
  )
}

// ---------- Pagination: tampilkan rentang dan total ----------
export function Halaman({ pagination, onPindah, satuan = 'laporan' }) {
  if (!pagination || pagination.total === 0) return null
  const { page, per_page, total } = pagination
  const jumlahHalaman = Math.ceil(total / per_page)
  const dari = (page - 1) * per_page + 1
  const sampai = Math.min(page * per_page, total)
  return (
    <div className="pagination">
      <span className="muted">Menampilkan {dari}–{sampai} dari {total} {satuan}</span>
      {jumlahHalaman > 1 && (
        <>
          <button className="btn btn-sm" disabled={page <= 1} onClick={() => onPindah(page - 1)}>Sebelumnya</button>
          <button className="btn btn-sm" disabled={page >= jumlahHalaman} onClick={() => onPindah(page + 1)}>Berikutnya</button>
        </>
      )}
    </div>
  )
}

// ---------- Catatan batasan: apa yang TIDAK berarti / tidak dilakukan ----------
export function CatatanBatasan({ judul, poin }) {
  return (
    <div className="scope-note">
      <strong>{judul}</strong>
      <ul>
        {poin.map((p) => <li key={p}>{p}</li>)}
      </ul>
    </div>
  )
}

export function Disclaimer() {
  return (
    <CatatanBatasan
      judul="Tentang laporan pengguna"
      poin={[
        'Laporan berisi dugaan atau pengalaman pelapor, bukan bukti.',
        'Disetujui admin berarti laporan layak ditampilkan, bukan berarti tuduhannya pasti benar.',
      ]}
    />
  )
}

export function formatWaktu(iso) {
  return iso ? new Date(iso).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' }) : '-'
}

// ---------- Daftar laporan (gaya daftar jurnal: tanggal di kiri) ----------
// URL laporan ditampilkan sebagai teks biasa, tidak bisa diklik, supaya pengunjung tidak membuka situs berbahaya.
export function ListLaporan({ laporan, kosong = 'Belum ada laporan yang disetujui.' }) {
  if (laporan.length === 0) return <p className="muted">{kosong}</p>
  return (
    <ul className="jurnal">
      {laporan.map((r) => {
        const tgl = new Date(r.published_at)
        return (
          <li key={r.id}>
            <div className="tanggal" title={formatWaktu(r.published_at)}>
              <b>{String(tgl.getDate()).padStart(2, '0')}</b>
              {tgl.toLocaleString('id-ID', { month: 'short' })}
            </div>
            <div>
              <Link to={`/laporan/${r.id}`} className="judul">{r.title}</Link>
              <div className="meta">
                <span className="label-kat">{r.category_name}</span>
                <code>{r.domain}</code>
                oleh {r.username}
              </div>
            </div>
          </li>
        )
      })}
    </ul>
  )
}

// ---------- Dialog konfirmasi untuk aksi yang tidak bisa dibatalkan ----------
// Memakai elemen <dialog> bawaan browser. Fokus awal ada di tombol aman ("Batal").
export function DialogKonfirmasi({ buka, judul, isi, labelAksi, onBatal, onSetuju }) {
  const ref = useRef(null)
  useEffect(() => {
    if (buka && !ref.current.open) ref.current.showModal()
    if (!buka && ref.current.open) ref.current.close()
  }, [buka])

  return (
    <dialog ref={ref} onCancel={onBatal} aria-labelledby="judul-dialog">
      {buka && (
        <>
          <h2 id="judul-dialog">{judul}</h2>
          <p>{isi}</p>
          <div className="actions">
            <button className="btn" onClick={onBatal} autoFocus>Batal</button>
            <button className="btn btn-danger" onClick={onSetuju}>{labelAksi}</button>
          </div>
        </>
      )}
    </dialog>
  )
}
