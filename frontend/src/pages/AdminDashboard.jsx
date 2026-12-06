import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api'
import { PesanError } from '../komponen'

// Reporting sederhana: jumlah laporan per status dan per kategori.
export default function AdminDashboard() {
  const [s, setS] = useState(null)
  const [error, setError] = useState(null)

  useEffect(() => {
    api('GET', '/admin/stats').then((res) => setS(res.data)).catch(setError)
  }, [])

  return (
    <>
      <div className="page-head">
        <h1>Dashboard admin</h1>
        <div className="actions-inline">
          <Link to="/admin/laporan" className="btn btn-primary">Tinjau laporan</Link>
          <Link to="/admin/kategori" className="btn">Kelola kategori</Link>
        </div>
      </div>
      <PesanError error={error} />

      {!s ? (
        !error && <p className="muted">Memuat statistik…</p>
      ) : (
        <>
          <p className="muted">
            {s.per_status.pending === 0
              ? 'Tidak ada laporan yang menunggu tinjauan.'
              : `${s.per_status.pending} laporan menunggu tinjauan.`}{' '}
            Jumlah akun terdaftar: {s.total_user}.
          </p>

          <h2>Laporan per status</h2>
          <div className="table-wrap" style={{ maxWidth: 420 }}>
            <table className="table">
              <thead><tr><th>Status</th><th className="num">Jumlah</th></tr></thead>
              <tbody>
                <tr><td>Menunggu tinjauan</td><td className="num">{s.per_status.pending}</td></tr>
                <tr><td>Disetujui</td><td className="num">{s.per_status.approved}</td></tr>
                <tr><td>Ditolak</td><td className="num">{s.per_status.rejected}</td></tr>
                <tr><th>Total</th><th className="num">{s.total}</th></tr>
              </tbody>
            </table>
          </div>

          <h2>Laporan per kategori</h2>
          <div className="table-wrap" style={{ maxWidth: 420 }}>
            <table className="table">
              <thead><tr><th>Kategori</th><th className="num">Jumlah</th></tr></thead>
              <tbody>
                {s.per_kategori.map((k) => (
                  <tr key={k.name}><td>{k.name}</td><td className="num">{k.total}</td></tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="caption">Semua status dihitung, termasuk laporan yang belum tampil ke publik.</p>
        </>
      )}
    </>
  )
}
