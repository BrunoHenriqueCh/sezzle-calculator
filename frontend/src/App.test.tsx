import { describe, it, expect, vi, afterEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import App from './App'

// Restore global functions after each test to prevent mock interference.
afterEach(() => {
    vi.unstubAllGlobals()
})

describe('Calculator', () => {
    it('should display the entered numbers', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '1' }))
        await user.click(screen.getByRole('button', { name: '2' }))
        await user.click(screen.getByRole('button', { name: '3' }))

        expect(screen.getByTestId('display')).toHaveTextContent('123')
    })

    it('should clear the display', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: 'AC' }))

        expect(screen.getByTestId('display')).toHaveTextContent(/^0$/)
    })

    it('should prevent multiple decimal points', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '1' }))
        await user.click(screen.getByRole('button', { name: '.' }))
        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '.' }))

        expect(screen.getByTestId('display')).toHaveTextContent(/^1\.5$/)
    })


    it('should remove the last digit', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '1' }))
        await user.click(screen.getByRole('button', { name: '2' }))
        await user.click(screen.getByRole('button', { name: '⌫' }))

        expect(screen.getByTestId('display')).toHaveTextContent(/^1$/)
    })

    it('should toggle the sign of a number', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '±' }))

        expect(screen.getByTestId('display')).toHaveTextContent(/^-5$/)

        await user.click(screen.getByRole('button', { name: '±' }))

        expect(screen.getByTestId('display')).toHaveTextContent(/^5$/)
    })

    it('should replace the display when entering the second operand', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '1' }))
        await user.click(screen.getByRole('button', { name: '2' }))
        await user.click(screen.getByRole('button', { name: '+' }))
        await user.click(screen.getByRole('button', { name: '5' }))

        expect(screen.getByTestId('display')).toHaveTextContent(/^5$/)
    })

    it('should calculate the sum and display the result', async () => {
        const user = userEvent.setup()

        // Simulate a successful backend response without making a real HTTP request.
        const fetchMock = vi.fn().mockResolvedValue({
            ok: true,
            json: async () => ({ result: 17 })
        })

        vi.stubGlobal('fetch', fetchMock)

        render(<App />)

        await user.click(screen.getByRole('button', { name: '1' }))
        await user.click(screen.getByRole('button', { name: '2' }))
        await user.click(screen.getByRole('button', { name: '+' }))
        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '=' }))

        expect(await screen.findByText('17')).toBeInTheDocument()

        // Verify that the frontend sends the expected API request.
        expect(fetchMock).toHaveBeenCalledWith('/api/calculate', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                operation: 'add',
                a: 12,
                b: 5
            })
        })
    })

    it('should calculate a subtraction', async () => {
        const user = userEvent.setup()

        const fetchMock = vi.fn().mockResolvedValue({
            ok: true,
            json: async () => ({ result: 22 })
        })

        vi.stubGlobal('fetch', fetchMock)

        render(<App />)

        await user.click(screen.getByRole('button', { name: '9' }))
        await user.click(screen.getByRole('button', { name: '8' }))
        await user.click(screen.getByRole('button', { name: '−' }))
        await user.click(screen.getByRole('button', { name: '7' }))
        await user.click(screen.getByRole('button', { name: '6' }))
        await user.click(screen.getByRole('button', { name: '=' }))

        expect(await screen.findByText('22')).toBeInTheDocument()

        expect(fetchMock).toHaveBeenCalledWith('/api/calculate', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                operation: 'subtract',
                a: 98,
                b: 76
            })
        })
    })

    it('should calculate a multiplication', async () => {
        const user = userEvent.setup()

        const fetchMock = vi.fn().mockResolvedValue({
            ok: true,
            json: async () => ({ result: 20 })
        })

        vi.stubGlobal('fetch', fetchMock)

        render(<App />)

        await user.click(screen.getByRole('button', { name: '4' }))
        await user.click(screen.getByRole('button', { name: '×' }))
        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '=' }))

        expect(await screen.findByText('20')).toBeInTheDocument()

        expect(fetchMock).toHaveBeenCalledWith('/api/calculate', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                operation: 'multiply',
                a: 4,
                b: 5
            })
        })
    })

    it('should allow the second operand to start with a decimal point', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '+' }))
        await user.click(screen.getByRole('button', { name: '.' }))
        await user.click(screen.getByRole('button', { name: '2' }))

        expect(screen.getByTestId('display'))
            .toHaveTextContent(/^0\.2$/)
    })

    it('should display zero when the last digit is removed', async () => {
        const user = userEvent.setup()

        render(<App />)

        await user.click(screen.getByRole('button', { name: '7' }))
        await user.click(screen.getByRole('button', { name: '⌫' }))

        expect(screen.getByTestId('display'))
            .toHaveTextContent(/^0$/)
    })



    it('should display an error when dividing by zero', async () => {
        const user = userEvent.setup()

        // Simulate an HTTP error returned by the backend.
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
            ok: false,
            status: 400,
            json: async () => ({ error: 'Cannot divide by 0' })
        }))

        render(<App />)

        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '÷' }))
        await user.click(screen.getByRole('button', { name: '0' }))
        await user.click(screen.getByRole('button', { name: '=' }))

        expect(await screen.findByRole('alert'))
            .toHaveTextContent('Cannot divide by 0')
    })

    it('should display an error when the server is unavailable', async () => {
        const user = userEvent.setup()

        // Simulate a rejected network request.
        vi.stubGlobal('fetch', vi.fn().mockRejectedValue(
            new Error('Network error')
        ))

        render(<App />)

        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '+' }))
        await user.click(screen.getByRole('button', { name: '2' }))
        await user.click(screen.getByRole('button', { name: '=' }))

        expect(await screen.findByRole('alert'))
            .toHaveTextContent('Unable to connect to the server')
    })

    it('should not call the API without a selected operation', async () => {
        const user = userEvent.setup()

        const fetchMock = vi.fn()
        vi.stubGlobal('fetch', fetchMock)

        render(<App />)

        await user.click(screen.getByRole('button', { name: '5' }))
        await user.click(screen.getByRole('button', { name: '=' }))

        expect(fetchMock).not.toHaveBeenCalled()

        expect(screen.getByTestId('display'))
            .toHaveTextContent(/^5$/)
    })
})

