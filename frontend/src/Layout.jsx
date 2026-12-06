import { createContext, useContext, useEffect, useState } from 'react'
import { Link, NavLink, Navigate, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { api } from './api'
import { loadUser } from './authState'
import { IDENTITAS, PAKAI_MOCK } from './config'
import { resetMock } from './mock'
import { Notice, PesanError } from './komponen'

// ---------- Status login (siapa yang sedang login) ----------
const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [siap, setSiap] = useState(false)
  const [authError, setAuthError] = useState(null)

  async function muatUlang() {
    try {
      setUser(await loadUser(api))
      setAuthError(null)
    } catch (err) {
      setUser(null)
      setAuthError(err)
    } finally {
      setSiap(true)
    }
  }

  useEffect(() => {
    muatUlang()
  }, [])

  return <AuthContext.Provider value={{ user, siap, authError, muatUlang }}>{children}</AuthContext.Provider>
}

export function useAuth() {
  return useContext(AuthContext)
}

// Melindungi halaman. Ini hanya untuk tampilan; pengecekan sebenarnya tetap di backend.
export function WajibRole({ role }) {
  const { user, siap, authError } = useAuth()
  const lokasi = useLocation()
  if (!siap) return <p className="muted">Memuat…</p>
  if (authError) return <PesanError error={authError} />
  if (!user) return <Navigate to="/login" state={{ dari: lokasi.pathname }} replace />
  if (role === 'admin' && user.role !== 'admin') return <Notice nada="critical">Halaman ini hanya untuk admin.</Notice>
  return <Outlet />
}

// ---------- Kerangka halaman: navbar, isi, footer ----------
export default function Layout() {
  const { user, muatUlang, authError } = useAuth()
  const [logoutError, setLogoutError] = useState(null)
  const navigate = useNavigate()

  async function logout() {
    try {
      setLogoutError(null)
      await api('POST', '/auth/logout')
      await muatUlang()
      navigate('/')
    } catch (err) {
      setLogoutError(err)
    }
  }

  return (
    <>
      <header className="appbar">
        <div className="container">
          <Link className="brand" to="/">cyber<span>guard</span></Link>
          <nav>
            <NavLink className="chip" to="/" end>Beranda</NavLink>
            <NavLink className="chip" to="/laporan">Laporan</NavLink>
            {user && <NavLink className="chip" to="/saya/laporan">Laporan saya</NavLink>}
            {user?.role === 'admin' && <NavLink className="chip" to="/admin">Admin</NavLink>}
          </nav>
          <div className="akun">
            {user ? (
              <>
                <span className="small muted">Masuk sebagai {user.username}</span>
                <button className="btn btn-sm" onClick={logout}>Keluar</button>
              </>
            ) : (
              <>
                <NavLink className="chip" to="/login">Masuk</NavLink>
                <NavLink className="chip" to="/register">Daftar</NavLink>
              </>
            )}
          </div>
        </div>
      </header>

      <main className="container">
        <PesanError error={authError || logoutError} />
        <Outlet />
      </main>

      {/* Identitas mahasiswa (wajib soal UTS). Ubah di src/config.js */}
      <footer className="small">
        <div className="container">
          <div>
            {IDENTITAS.map((m) => (
              <div key={m.nim}>NIM {m.nim} · {m.nama} · Kelas {m.kelas}</div>
            ))}
          </div>
          <div className="muted">
            UTS Penerapan Teknologi Internet 2026/2027
            {PAKAI_MOCK && (
              <button
                className="btn btn-quiet btn-sm"
                onClick={() => {
                  resetMock()
                  window.location.href = '/'
                }}
              >
                Reset data demo
              </button>
            )}
          </div>
        </div>
      </footer>
    </>
  )
}
