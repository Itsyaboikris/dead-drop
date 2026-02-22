import { useState } from 'react'
import './App.css'

function App() {
  const [file, setFile] = useState(null)
  const [loading, setLoading] = useState(false)
  const [shareUrl, setShareUrl] = useState('')
  const [error, setError] = useState('')

  async function handleSubmit(e) {
    e.preventDefault()
    if (!file) return
    setLoading(true)
    setError('')
    setShareUrl('')
    try {
      const formData = new FormData()
      formData.append('file', file)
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

  function handleCopy() {
    if (!shareUrl) return
    navigator.clipboard.writeText(shareUrl)
  }

  return (
    <div className="app">
      <h1>DeadDrop</h1>
      <p className="tagline">Share a file. Link expires in 24 hours.</p>
      <form onSubmit={handleSubmit}>
        <input
          type="file"
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
          disabled={loading}
        />
        <button type="submit" disabled={!file || loading}>
          {loading ? 'Uploading…' : 'Upload'}
        </button>
      </form>
      {error && <p className="error">{error}</p>}
      {shareUrl && (
        <div className="share">
          <label>Share link:</label>
          <div className="share-row">
            <input type="text" readOnly value={shareUrl} />
            <button type="button" onClick={handleCopy}>
              Copy
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

export default App
