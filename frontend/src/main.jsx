import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import './styles.css'

import Layout, { AuthProvider, WajibRole } from './Layout'
import Beranda from './pages/Beranda'
import HasilScan from './pages/HasilScan'
import DaftarLaporan from './pages/DaftarLaporan'
import DetailLaporan from './pages/DetailLaporan'
import Website from './pages/Website'
import Login from './pages/Login'
import Register from './pages/Register'
import LaporanSaya from './pages/LaporanSaya'
import FormLaporan from './pages/FormLaporan'
import AdminDashboard from './pages/AdminDashboard'
import AdminLaporan from './pages/AdminLaporan'
import AdminKategori from './pages/AdminKategori'

// Daftar halaman.
ReactDOM.createRoot(document.getElementById('root')).render(
  <BrowserRouter>
    <AuthProvider>
      <Routes>
        <Route element={<Layout />}>
          {/* Publik */}
          <Route path="/" element={<Beranda />} />
          <Route path="/scan/:id" element={<HasilScan />} />
          <Route path="/laporan" element={<DaftarLaporan />} />
          <Route path="/laporan/:id" element={<DetailLaporan />} />
          <Route path="/website/:domain" element={<Website />} />
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />

          {/* User yang login (user & admin) */}
          <Route element={<WajibRole role="user" />}>
            <Route path="/saya/laporan" element={<LaporanSaya />} />
            <Route path="/saya/laporan/baru" element={<FormLaporan mode="buat" />} />
            <Route path="/saya/laporan/:id/edit" element={<FormLaporan mode="edit" />} />
          </Route>

          {/* Admin */}
          <Route element={<WajibRole role="admin" />}>
            <Route path="/admin" element={<AdminDashboard />} />
            <Route path="/admin/laporan" element={<AdminLaporan />} />
            <Route path="/admin/laporan/baru" element={<FormLaporan mode="admin-buat" />} />
            <Route path="/admin/laporan/:id/edit" element={<FormLaporan mode="admin-edit" />} />
            <Route path="/admin/kategori" element={<AdminKategori />} />
          </Route>

          <Route path="*" element={<p>Halaman tidak ditemukan. <a href="/">Kembali ke beranda</a></p>} />
        </Route>
      </Routes>
    </AuthProvider>
  </BrowserRouter>
)
