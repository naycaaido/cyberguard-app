import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'
import { validasiLaporan } from '../validasi'
import { reportPayload } from '../reportPayload'
import { Field, Notice, PesanError } from '../komponen'

// Satu form untuk 4 keperluan: user buat/edit, admin buat/edit.
const PENGATURAN = {
  buat: { judul: 'Buat laporan', tombol: 'Kirim laporan', method: 'POST', path: () => '/reports', kembali: '/saya/laporan' },
  edit: { judul: 'Edit laporan', tombol: 'Simpan dan kirim ulang', method: 'PATCH', path: (id) => `/me/reports/${id}`, ambil: (id) => `/me/reports/${id}`, kembali: '/saya/laporan' },
  'admin-buat': { judul: 'Buat laporan (admin)', tombol: 'Simpan laporan', method: 'POST', path: () => '/admin/reports', kembali: '/admin/laporan', admin: true },
  'admin-edit': { judul: 'Edit laporan (admin)', tombol: 'Simpan perubahan', method: 'PATCH', path: (id) => `/admin/reports/${id}`, ambil: (id) => `/admin/reports/${id}`, kembali: '/admin/laporan' },
}

export default function FormLaporan({ mode }) {
  const atur = PENGATURAN[mode]
  const { id } = useParams()
  const navigate = useNavigate()
  const [form, setForm] = useState({ reported_url: '', title: '', category_id: '', description: '', status: 'approved' })
  const [kategori, setKategori] = useState([])
  const [errors, setErrors] = useState({})
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    api('GET', '/categories').then((res) => setKategori(res.data)).catch(setError)
    if (atur.ambil) {
      api('GET', atur.ambil(id))
        .then(({ data }) => setForm((f) => ({ ...f, reported_url: data.reported_url, title: data.title, category_id: data.category_id, description: data.description })))
        .catch(setError)
    }
  }, [mode, id])

  const ubah = (nama) => (e) => setForm({ ...form, [nama]: e.target.value })
  const kelas = (nama) => `input ${errors[nama] ? 'invalid' : ''}`

  async function kirim(e) {
    e.preventDefault()
    const err = validasiLaporan(form)
    setErrors(err)
    if (Object.keys(err).length) return

    setLoading(true)
    setError(null)
    try {
      await api(atur.method, atur.path(id), reportPayload(form, !!atur.admin))
      navigate(atur.kembali)
    } catch (e2) {
      setErrors(e2.fields || {})
      setError(e2)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="form-width">
      <h1>{atur.judul}</h1>
      {mode === 'edit' && (
        <Notice nada="provisional">Setelah disimpan, laporan kembali menunggu tinjauan admin dan tidak tampil ke publik sampai disetujui.</Notice>
      )}
      <PesanError error={error} />

      <form onSubmit={kirim} noValidate>
        <Field label="URL website" hint="Diawali http:// atau https://. URL ditampilkan sebagai teks, tidak bisa diklik." error={errors.reported_url} htmlFor="reported_url">
          <input id="reported_url" className={kelas('reported_url')} placeholder="https://…" value={form.reported_url} onChange={ubah('reported_url')} />
        </Field>
        <Field label="Judul" hint={`10–150 karakter. Saat ini ${form.title.trim().length}.`} error={errors.title} htmlFor="title">
          <input id="title" className={kelas('title')} value={form.title} onChange={ubah('title')} />
        </Field>
        <Field label="Kategori" error={errors.category_id} htmlFor="category_id">
          <select id="category_id" className={kelas('category_id')} value={form.category_id} onChange={ubah('category_id')}>
            <option value="">Pilih kategori</option>
            {kategori.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </Field>
        <Field
          label="Deskripsi"
          hint={`Ceritakan apa yang terjadi. 20–2000 karakter, saat ini ${form.description.trim().length}. Jangan tulis password, token, atau data pribadi.`}
          error={errors.description}
          htmlFor="description"
        >
          <textarea id="description" rows={6} className={kelas('description')} value={form.description} onChange={ubah('description')} />
        </Field>
        {atur.admin && (
          <Field label="Status" htmlFor="status">
            <select id="status" className="input" value={form.status} onChange={ubah('status')}>
              <option value="approved">Disetujui (langsung tampil)</option>
              <option value="pending">Menunggu tinjauan</option>
              <option value="rejected">Ditolak</option>
            </select>
          </Field>
        )}
        <div className="actions">
          <button type="button" className="btn" onClick={() => navigate(atur.kembali)}>Batal</button>
          <button className="btn btn-primary" disabled={loading}>{loading ? 'Menyimpan…' : atur.tombol}</button>
        </div>
      </form>
    </div>
  )
}
