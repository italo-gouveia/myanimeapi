import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { NotFoundPage } from './NotFoundPage'

function renderPage() {
  return render(
    <MemoryRouter>
      <NotFoundPage />
    </MemoryRouter>,
  )
}

describe('NotFoundPage', () => {
  it('renders 404 heading', () => {
    renderPage()
    expect(screen.getByRole('heading', { name: /404/i })).toBeInTheDocument()
  })

  it('renders page not found message', () => {
    renderPage()
    expect(screen.getByText(/page not found/i)).toBeInTheDocument()
  })

  it('renders link back to catalog', () => {
    renderPage()
    const link = screen.getByRole('link', { name: /back to catalog/i })
    expect(link).toBeInTheDocument()
    expect(link).toHaveAttribute('href', '/')
  })
})
