import { useState } from 'react'
import { Routes, Route } from 'react-router-dom'
import './App.css'
import DownloadPage from './DownloadPage.jsx'

function UploadPage() {
  const [file, setFile] = useState(null)
  const [singleUse, setSingleUse] = useState(false)
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [shareUrl, setShareUrl] = useState('')
  const [error, setError] = useState('')
  const [copied, setCopied] = useState(false)

  async function handleSubmit(e) {
    e.preventDefault()
    if (!file) return
    setLoading(true)
    setError('')
    setShareUrl('')
    setCopied(false)
    try {
      const formData = new FormData()
      formData.append('file', file)
      if (singleUse) formData.append('single_use', '1')
      if (password.trim()) formData.append('password', password.trim())
      const res = await fetch('/upload', {
        method: 'POST',
        body: formData,
      })
      if (!res.ok) {
        const text = await res.text()
        throw new Error(text || res.statusText)
      }
      const data = await res.json()
      const url = `${window.location.origin}${data.url}`
      setShareUrl(url)
    } catch (err) {
      setError(err.message || 'Upload failed')
    } finally {
      setLoading(false)
    }
  }

  async function handleCopy() {
    if (!shareUrl) return
    await navigator.clipboard.writeText(shareUrl)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <div className="app">
      <div className="container">
        <div className="header">
          <h1 className="title">DeadDrop</h1>
          <p className="tagline">Leave a file. Get a link. It’s gone in 24 hours.</p>
        </div>
        <form className="form" onSubmit={handleSubmit}>
          <input
            type="file"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            disabled={loading}
          />
          <label className="checkbox-label">
            <input
              type="checkbox"
              checked={singleUse}
              onChange={(e) => setSingleUse(e.target.checked)}
              disabled={loading}
            />
            <span>One-time download (link dies after first view)</span>
          </label>
          <div className="form-field">
            <label htmlFor="password" className="share-label">Password (optional)</label>
            <input
              id="password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Leave empty for no password"
              disabled={loading}
              className="text-input"
            />
          </div>
          <button type="submit" className="btn" disabled={!file || loading}>
            {loading ? 'Uploading…' : 'Drop it'}
          </button>
        </form>
        {error && <p className="error">{error}</p>}
        {shareUrl && (
          <div className="share">
            <p className="share-label">Your link</p>
            <div className="share-row">
              <input type="text" readOnly value={shareUrl} />
              <button type="button" className="btn" onClick={handleCopy}>
                Copy
              </button>
            </div>
            {copied && <p className="copied">Copied.</p>}
          </div>
        )}
        <p className="footer">No account. No trace.</p>
      </div>
    </div>
  )
}

function App() {
  return (
    <Routes>
      <Route path="/" element={<UploadPage />} />
      <Route path="/d/:id" element={<DownloadPage />} />
    </Routes>
  )
}

export default App
