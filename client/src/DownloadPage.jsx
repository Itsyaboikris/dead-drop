import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import './App.css'

export default function DownloadPage() {
  const { id } = useParams()
  const [state, setState] = useState('loading') // loading | gone | password | ready
  const [meta, setMeta] = useState(null)
  const [password, setPassword] = useState('')
  const [wrongPassword, setWrongPassword] = useState(false)
  const [downloading, setDownloading] = useState(false)

  useEffect(() => {
    if (!id) {
      setState('gone')
      return
    }
    let cancelled = false
    async function load() {
      try {
        const res = await fetch(`/d/${id}/meta`)
        if (cancelled) return
        if (res.status === 404) {
          setState('gone')
          return
        }
        if (!res.ok) {
          setState('gone')
          return
        }
        const data = await res.json()
        setMeta(data)
        if (data.password_required) {
          setState('password')
        } else {
          setState('ready')
        }
      } catch {
        if (!cancelled) setState('gone')
      }
    }
    load()
    return () => { cancelled = true }
  }, [id])

  async function handlePasswordSubmit(e) {
    e.preventDefault()
    setWrongPassword(false)
    setDownloading(true)
    try {
      const body = new URLSearchParams({ password })
      const res = await fetch(`/d/${id}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
        body,
      })
      if (res.status === 401) {
        const data = await res.json().catch(() => ({}))
        if (data.error === 'wrong_password') {
          setWrongPassword(true)
          setDownloading(false)
          return
        }
      }
      if (!res.ok) {
        setState('gone')
        setDownloading(false)
        return
      }
      const blob = await res.blob()
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = meta?.filename || 'download'
      a.click()
      URL.revokeObjectURL(url)
      setState('gone') // one-time or just show "downloaded"
    } catch {
      setState('gone')
    } finally {
      setDownloading(false)
    }
  }

  async function handleDownload() {
    setDownloading(true)
    try {
      const res = await fetch(`/d/${id}`)
      if (!res.ok) {
        if (res.status === 404) setState('gone')
        setDownloading(false)
        return
      }
      const blob = await res.blob()
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = meta?.filename || 'download'
      a.click()
      URL.revokeObjectURL(url)
      setState('gone')
    } catch {
      setState('gone')
    } finally {
      setDownloading(false)
    }
  }

  if (state === 'loading') {
    return (
      <div className="app">
        <div className="container">
          <p className="tagline">Loading…</p>
        </div>
      </div>
    )
  }

  if (state === 'gone') {
    return (
      <div className="app">
        <div className="container">
          <h1 className="title">DeadDrop</h1>
          <p className="tagline">This link is gone or never existed.</p>
          <a href="/" className="link">Back to drop</a>
        </div>
      </div>
    )
  }

  if (state === 'password') {
    return (
      <div className="app">
        <div className="container">
          <h1 className="title">DeadDrop</h1>
          <p className="tagline">This file is protected. Enter the password.</p>
          <form className="form" onSubmit={handlePasswordSubmit}>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Password"
              disabled={downloading}
              className="text-input"
              autoFocus
            />
            {wrongPassword && <p className="error">Wrong password.</p>}
            <button type="submit" className="btn" disabled={downloading}>
              {downloading ? 'Downloading…' : 'Unlock'}
            </button>
          </form>
          <a href="/" className="link">Back to drop</a>
        </div>
      </div>
    )
  }

  return (
    <div className="app">
      <div className="container">
        <h1 className="title">DeadDrop</h1>
        <p className="tagline">
          {meta?.filename ? (
            <>Ready: <strong>{meta.filename}</strong></>
          ) : (
            'Ready to download.'
          )}
        </p>
        <button className="btn" onClick={handleDownload} disabled={downloading}>
          {downloading ? 'Downloading…' : 'Download'}
        </button>
        <a href="/" className="link">Back to drop</a>
      </div>
    </div>
  )
}
