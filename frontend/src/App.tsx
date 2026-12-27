
import { useState } from 'react'
import './App.css'

// Restrict supported operations to the backend API contract.
type Operation = 'add' | 'subtract' | 'multiply' | 'divide'

const operationSymbols = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷'
}

function App() {
  // Store the display as a string to preserve decimal input.
  const [display, setDisplay] = useState<string>('0')
  // Store the first operand and the selected arithmetic operation.
  const [firstOperand, setFirstOperand] = useState<number | null>(null)
  const [operation, setOperation] = useState<Operation | null>(null)
  // Indicates whether the next input should replace the display.
  const [waitingForOperand, setWaitingForOperand] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  function handleOperation(selectedOperation: Operation) {
    if (loading) {
      return
    }

    setError(null)
    setFirstOperand(Number(display))
    setOperation(selectedOperation)

    // The next digit should replace the current display.
    setWaitingForOperand(true)
  }

  function handleNumber(number: string) {
    
    if (loading) {
      return
    }

    setError(null)

    // Replace the display for a new operand; otherwise append the digit.
    if (waitingForOperand || display === '0') {
      setDisplay(number)
      setWaitingForOperand(false)
    } else {
      setDisplay(display + number)
    }
  }

  function handleClear() {
    if (loading) {
      return
    }

    // Reset the calculator to its initial state.
    setDisplay('0')
    setFirstOperand(null)
    setOperation(null)
    setWaitingForOperand(false)
    setError(null)
  }

  function handleDecimal() {
    if (loading) {
      return
    }

    setError(null)

    if (waitingForOperand) {
      setDisplay('0.')
      setWaitingForOperand(false)
      return
    }

    // Prevent multiple decimal points in the same operand.
    if (!display.includes('.')) {
      setDisplay(display + '.')
    }
  }

  function handleBackspace() {
    if (loading || waitingForOperand) {
      return
    }

    setError(null)
    // Remove the last character from the current input.
    const newDisplay = display.slice(0, -1)

    if (newDisplay === '' || newDisplay === '-') {
      setDisplay('0')
    } else {
      setDisplay(newDisplay)
    }
  }

  function handleToggleSign() {
    if (loading || waitingForOperand) {
      return
    }

    if (display === '0') {
      return
    }

    setError(null)

    // Toggle the sign without converting the input to a number.
    if (display.startsWith('-')) {
      setDisplay(display.slice(1))
    } else {
      setDisplay('-' + display)
    }
  }

  async function handleEquals() {
    // Both operands and an operation are required.
    if (
      firstOperand === null ||
      operation === null ||
      waitingForOperand ||
      loading
    ) {
      return
    }

    setLoading(true)
    setError(null)

    try {
      // Send the operands to the backend for calculation.
      const response = await fetch('/api/calculate', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({
          operation: operation,
          a: firstOperand,
          b: Number(display)
        })
      })

      const data = await response.json()

      // Fetch does not throw automatically for HTTP errors.
      if (!response.ok) {
        setError(data.error || 'Calculation failed')
        return
      }

      // Display the result and reset the operation state.
      setDisplay(String(data.result))
      setFirstOperand(null)
      setOperation(null)
      setWaitingForOperand(true)

    } catch {
      setError('Unable to connect to the server')
    } finally {
      // Reset the loading state regardless of the outcome.
      setLoading(false)
    }
  }

  return (
    <main className="app">
      <div className="calculator">
        <h1>Calculator</h1>

        <div className="display">
          <span className="expression">
            {firstOperand !== null && operation !== null
              ? `${firstOperand} ${operationSymbols[operation]}`
              : ''}
          </span>

          <span className="result" data-testid="display">
            {display}
          </span>
        </div>

        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}

        <div className="keypad">
          <button onClick={handleClear}>AC</button>
          <button onClick={handleToggleSign}>±</button>
          <button onClick={handleBackspace}>⌫</button>
          <button className="operator" onClick={() => handleOperation('divide')}>÷</button>

          <button onClick={() => handleNumber('7')}>7</button>
          <button onClick={() => handleNumber('8')}>8</button>
          <button onClick={() => handleNumber('9')}>9</button>
          <button className="operator" onClick={() => handleOperation('multiply')}>×</button>

          <button onClick={() => handleNumber('4')}>4</button>
          <button onClick={() => handleNumber('5')}>5</button>
          <button onClick={() => handleNumber('6')}>6</button>
          <button className="operator" onClick={() => handleOperation('subtract')}>−</button>

          <button onClick={() => handleNumber('1')}>1</button>
          <button onClick={() => handleNumber('2')}>2</button>
          <button onClick={() => handleNumber('3')}>3</button>
          <button className="operator" onClick={() => handleOperation('add')}>+</button>

          <button className="zero" onClick={() => handleNumber('0')}>0</button>
          <button onClick={handleDecimal}>.</button>

          <button
            className="equals"
            onClick={handleEquals}
            disabled={loading}
          >
            {loading ? '...' : '='}
          </button>
        </div>
      </div>
    </main>
  )
}

export default App
