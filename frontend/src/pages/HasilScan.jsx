import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api } from '../api'
import { ApiError } from '../apiError'
import { sisaMasaScan } from '../scanExpiry'
import { CatatanBatasan, Ikon, Notice, PesanError, StatusBadge, formatWaktu } from '../komponen'

const JEDA_POLLING = 20000 // 20 detik
const MAKS_POLLING = 5

// Halaman hasil pemeriksaan URL.
export default function HasilScan() {
  const { id } = useParams()
  const [scan, setScan] = useState(null)
  const [error, setError] = useState(null)
  const [jumlahPoll, setJumlahPoll] = useState(0)
  const [refreshing, setRefreshing] = useState(false)
  const timer = useRef(null)

  useEffect(() => {
    api('GET', `/scans/${id}`).then((res) => setScan(res.data)).catch(setError)
  }, [id])

  // Invalidate a result even if the page stays open past its deadline.
  useEffect(() => {
    if (!scan) return
    let timeout
    function periksaKedaluwarsa() {
      const sisa = sisaMasaScan(scan)
      if (sisa === null) return
      if (sisa === 0) {
        setScan(null)
        setError(new ApiError(410, 'Hasil pemeriksaan sudah kedaluwarsa. Silakan periksa ulang.'))
      } else timeout = setTimeout(periksaKedaluwarsa, Math.min(sisa, 2147483647))
    }
    periksaKedaluwarsa()
    return () => clearTimeout(timeout)
  }, [scan])

  // Minta backend menanyakan status ke VirusTotal.
  async function refresh() {
    setRefreshing(true)
    try {
      const res = await api('POST', `/scans/${id}/refresh`)
      setScan(res.data)
    } catch (err) {
      setError(err)
    } finally {
      setRefreshing(false)
    }
  }

  // Polling otomatis selama masih pending: tiap 20 detik, maksimal 5 kali.
  useEffect(() => {
    if (scan?.status !== 'pending' || jumlahPoll >= MAKS_POLLING) return
    timer.current = setTimeout(async () => {
      setJumlahPoll((n) => n + 1)
      await refresh()
    }, JEDA_POLLING)
    return () => clearTimeout(timer.current)
  }, [scan, jumlahPoll])

  if (error) {
    return (
      <>
        <h1>Hasil pemeriksaan</h1>
        <PesanError error={error} />
        <Link to="/">Periksa URL lain</Link>
      </>
    )
  }
  if (!scan) return <p className="muted">Memuat hasil pemeriksaan…</p>

  const r = scan.result
  return (
    <>
      <h1>Hasil pemeriksaan</h1>

      <dl className="datalist">
        <dt>URL</dt>
        <dd><code>{scan.url}</code></dd>
        <dt>Hostname</dt>
        <dd>{scan.hostname}</dd>
        <dt>Status</dt>
        <dd><StatusBadge status={'scan_' + scan.status} /></dd>
        <dt>Hasil disimpan sampai</dt>
        <dd>{formatWaktu(scan.expires_at)} <span className="caption">(setelah itu perlu diperiksa ulang)</span></dd>
      </dl>

      {scan.status === 'pending' && (
        <Notice nada="provisional">
          <div>
            VirusTotal belum selesai menganalisis URL ini.{' '}
            {jumlahPoll < MAKS_POLLING
              ? `Halaman ini memeriksa otomatis setiap 20 detik (${jumlahPoll} dari ${MAKS_POLLING} kali).`
              : 'Pemeriksaan otomatis sudah berhenti. Coba periksa lagi beberapa saat lagi.'}
          </div>
          <button className="btn btn-sm" style={{ marginTop: 8 }} onClick={refresh} disabled={refreshing}>
            {refreshing ? 'Memeriksa…' : 'Periksa status sekarang'}
          </button>
        </Notice>
      )}

      {scan.status === 'failed' && (
        <Notice nada="critical">Pemeriksaan gagal, jadi belum ada hasil untuk URL ini. Ini bukan berarti URL aman. Coba lagi nanti.</Notice>
      )}

      {scan.status === 'completed' && r && (
        <>
          <h2>Hasil deteksi</h2>
          <div className="metrics">
            <Angka label="Berbahaya" nilai={r.malicious} nada="critical" ikon="critical" />
            <Angka label="Mencurigakan" nilai={r.suspicious} nada="caution" ikon="caution" />
            <Angka label="Tidak berbahaya" nilai={r.harmless} />
            <Angka label="Tidak terdeteksi" nilai={r.undetected} />
          </div>
          <p className="source">
            Jumlah mesin pemindai dari VirusTotal · dianalisis {formatWaktu(scan.external_analyzed_at)}
            {scan.dari_cache && ' · diambil dari hasil tersimpan (kurang dari 24 jam)'}
          </p>
          <CatatanBatasan
            judul="Cara membaca hasil ini"
            poin={[
              'Hasil hanya berlaku untuk URL di atas, bukan untuk seluruh website.',
              '0 berbahaya bukan berarti URL pasti aman; bisa jadi belum ada mesin yang mengenalinya.',
              'Analisis VirusTotal bisa berasal dari waktu sebelumnya, lihat tanggal analisis.',
            ]}
          />
        </>
      )}

      <h2>Laporan pengguna untuk {scan.hostname}</h2>
      <p>
        {scan.jumlah_laporan_hostname === 0
          ? 'Belum ada laporan yang disetujui untuk hostname ini.'
          : `Ada ${scan.jumlah_laporan_hostname} laporan yang sudah disetujui untuk hostname ini.`}{' '}
        {scan.jumlah_laporan_hostname > 0 && <Link to={`/website/${encodeURIComponent(scan.hostname)}`}>Lihat laporan untuk {scan.hostname}</Link>}
      </p>
      <Link to="/">Periksa URL lain</Link>
    </>
  )
}

// "Tidak berbahaya" dan "tidak terdeteksi" sengaja tanpa warna hijau.
function Angka({ label, nilai, nada, ikon }) {
  const aktif = nada && nilai > 0
  return (
    <div className={`metric ${aktif ? 'metric-' + nada : ''}`}>
      <div className="angka">{nilai}</div>
      <div className="label">{aktif && <Ikon nama={ikon} ukuran={14} />}{label}</div>
    </div>
  )
}
