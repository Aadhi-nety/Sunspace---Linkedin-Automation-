package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

// Point represents a 2D coordinate
type Point struct {
	X, Y float64
}

// HumanMouse implements Bézier curve mouse movements with natural variations
type HumanMouse struct {
	SpeedVariation float64
	Overshoot      bool
	MicroTremors   bool
}

func (hm *HumanMouse) MoveTo(page *rod.Page, x, y float64) error {
	// Default starting point
	currentPos := proto.Point{X: 100, Y: 100}

	// Generate Bézier curve control points
	controlPoints := hm.generateBezierControlPoints(currentPos.X, currentPos.Y, x, y)

	// Calculate steps along the curve
	steps := hm.calculateSteps(controlPoints)

	// Move along the curve
	for _, point := range steps {
		// Add micro-tremors
		if hm.MicroTremors && rand.Float64() < 0.3 {
			point.X += rand.Float64()*4 - 2
			point.Y += rand.Float64()*4 - 2
		}

		// Move mouse using proto.Point
		page.Mouse.MoveTo(proto.NewPoint(point.X, point.Y))

		// Variable speed with occasional pauses
		delay := hm.calculateStepDelay()
		time.Sleep(delay)
	}

	// Natural overshoot and correction
	if hm.Overshoot && rand.Float64() < 0.4 {
		overshootX := x + rand.Float64()*10 - 5
		overshootY := y + rand.Float64()*10 - 5
		page.Mouse.MoveTo(proto.NewPoint(overshootX, overshootY))
		time.Sleep(time.Millisecond * time.Duration(50+rand.Intn(100)))

		// Return to target
		page.Mouse.MoveTo(proto.NewPoint(x, y))
	}

	return nil
}

func (hm *HumanMouse) generateBezierControlPoints(startX, startY, endX, endY float64) []Point {
	// Random deviation from straight line
	deviation := rand.Float64() * 100
	angle := rand.Float64() * 2 * math.Pi

	cp1 := Point{
		X: startX + (endX-startX)*0.3 + math.Cos(angle)*deviation,
		Y: startY + (endY-startY)*0.3 + math.Sin(angle)*deviation,
	}

	cp2 := Point{
		X: startX + (endX-startX)*0.7 + math.Cos(angle+math.Pi)*deviation*0.5,
		Y: startY + (endY-startY)*0.7 + math.Sin(angle+math.Pi)*deviation*0.5,
	}

	return []Point{{startX, startY}, cp1, cp2, {endX, endY}}
}

func (hm *HumanMouse) calculateSteps(controlPoints []Point) []Point {
	var steps []Point
	stepsCount := 50 + rand.Intn(50) // Variable number of steps

	for i := 0; i <= stepsCount; i++ {
		t := float64(i) / float64(stepsCount)
		point := hm.bezierPoint(t, controlPoints)
		steps = append(steps, point)
	}

	return steps
}

func (hm *HumanMouse) bezierPoint(t float64, points []Point) Point {
	if len(points) == 1 {
		return points[0]
	}

	newPoints := make([]Point, len(points)-1)
	for i := 0; i < len(newPoints); i++ {
		newPoints[i] = Point{
			X: (1-t)*points[i].X + t*points[i+1].X,
			Y: (1-t)*points[i].Y + t*points[i+1].Y,
		}
	}

	return hm.bezierPoint(t, newPoints)
}

func (hm *HumanMouse) calculateStepDelay() time.Duration {
	// Variable speed: faster in middle, slower at start/end
	baseDelay := 10 + rand.Intn(20) // 10-30ms base
	variation := rand.Float64() * hm.SpeedVariation
	delayMs := float64(baseDelay) * (1 + variation)

	return time.Millisecond * time.Duration(delayMs)
}

// HumanTyping simulates realistic typing with variations
type HumanTyping struct {
	MinDelay        time.Duration
	MaxDelay        time.Duration
	TypoChance      float64
	BackspaceChance float64
}

func (ht *HumanTyping) Type(page *rod.Page, text string) error {
	// Use the TypeCharByChar method for older rod versions
	return TypeCharByChar(page, text)
}

func getRandomChar() string {
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	return string(chars[rand.Intn(len(chars))])
}

// HumanClick simulates human-like clicking with variation
func HumanClick(page *rod.Page, element *rod.Element) error {
	// Get element position
	box, err := element.Shape()
	if err != nil {
		// Fallback to clicking at center of viewport
		page.Mouse.MoveTo(proto.NewPoint(400, 300))
	} else {
		// Click at a slightly random position within the element
		rect := box.Box()
		offsetX := rect.X + rect.Width*rand.Float64()
		offsetY := rect.Y + rect.Height*rand.Float64()

		// Move to position with human-like motion
		mouse := &HumanMouse{
			SpeedVariation: 0.3,
			Overshoot:      true,
			MicroTremors:   true,
		}

		if err := mouse.MoveTo(page, offsetX, offsetY); err != nil {
			return err
		}
	}

	// Small pause before clicking
	time.Sleep(time.Millisecond * time.Duration(50+rand.Intn(100)))

	// Click with random pressure duration
	page.Mouse.Down(proto.InputMouseButtonLeft, 1)
	holdTime := time.Millisecond * time.Duration(50+rand.Intn(150))
	time.Sleep(holdTime)
	page.Mouse.Up(proto.InputMouseButtonLeft, 1)

	return nil
}

// HumanType wraps HumanTyping for easy use
func HumanType(page *rod.Page, text string) error {
	return TypeCharByChar(page, text)
}

// SimpleRandomSleep for basic timing
func SimpleRandomSleep(min, max int) {
	if min >= max {
		time.Sleep(time.Duration(min) * time.Second)
		return
	}
	delay := min + rand.Intn(max-min+1)
	time.Sleep(time.Duration(delay) * time.Second)
}

// TypeCharByChar for older rod versions without InsertText
func TypeCharByChar(page *rod.Page, text string) error {
	for _, char := range text {
		// Random delay between keystrokes
		delay := time.Millisecond * time.Duration(30+rand.Intn(90))
		time.Sleep(delay)

		// Simulate occasional typos (2% chance)
		if rand.Float64() < 0.02 {
			wrongChar := getRandomChar()
			// Type wrong character
			typeCharacter(page, wrongChar)
			time.Sleep(time.Millisecond * time.Duration(100+rand.Intn(200)))

			// Correct the typo
			page.Keyboard.Press(input.Backspace)
			time.Sleep(time.Millisecond * time.Duration(50+rand.Intn(100)))
		}

		// Type the correct character
		typeCharacter(page, string(char))

		// Occasional pause for "thinking" (5% chance)
		if rand.Float64() < 0.05 {
			time.Sleep(time.Millisecond * time.Duration(500+rand.Intn(1000)))
		}
	}

	// Occasional backspace corrections (5% chance)
	if rand.Float64() < 0.05 {
		time.Sleep(time.Millisecond * time.Duration(300+rand.Intn(500)))
		corrections := rand.Intn(3) + 1
		for i := 0; i < corrections; i++ {
			page.Keyboard.Press(input.Backspace)
			time.Sleep(time.Millisecond * time.Duration(50+rand.Intn(100)))
		}
	}

	return nil
}

// typeCharacter types a single character using keyboard presses
func typeCharacter(page *rod.Page, charStr string) {
	if len(charStr) == 0 {
		return
	}

	char := rune(charStr[0])

	// Map characters to keyboard keys for older rod API
	switch char {
	case 'a', 'A':
		if char == 'A' {
			pressWithShift(page, input.KeyA)
		} else {
			page.Keyboard.Press(input.KeyA)
		}
	case 'b', 'B':
		if char == 'B' {
			pressWithShift(page, input.KeyB)
		} else {
			page.Keyboard.Press(input.KeyB)
		}
	case 'c', 'C':
		if char == 'C' {
			pressWithShift(page, input.KeyC)
		} else {
			page.Keyboard.Press(input.KeyC)
		}
	case 'd', 'D':
		if char == 'D' {
			pressWithShift(page, input.KeyD)
		} else {
			page.Keyboard.Press(input.KeyD)
		}
	case 'e', 'E':
		if char == 'E' {
			pressWithShift(page, input.KeyE)
		} else {
			page.Keyboard.Press(input.KeyE)
		}
	case 'f', 'F':
		if char == 'F' {
			pressWithShift(page, input.KeyF)
		} else {
			page.Keyboard.Press(input.KeyF)
		}
	case 'g', 'G':
		if char == 'G' {
			pressWithShift(page, input.KeyG)
		} else {
			page.Keyboard.Press(input.KeyG)
		}
	case 'h', 'H':
		if char == 'H' {
			pressWithShift(page, input.KeyH)
		} else {
			page.Keyboard.Press(input.KeyH)
		}
	case 'i', 'I':
		if char == 'I' {
			pressWithShift(page, input.KeyI)
		} else {
			page.Keyboard.Press(input.KeyI)
		}
	case 'j', 'J':
		if char == 'J' {
			pressWithShift(page, input.KeyJ)
		} else {
			page.Keyboard.Press(input.KeyJ)
		}
	case 'k', 'K':
		if char == 'K' {
			pressWithShift(page, input.KeyK)
		} else {
			page.Keyboard.Press(input.KeyK)
		}
	case 'l', 'L':
		if char == 'L' {
			pressWithShift(page, input.KeyL)
		} else {
			page.Keyboard.Press(input.KeyL)
		}
	case 'm', 'M':
		if char == 'M' {
			pressWithShift(page, input.KeyM)
		} else {
			page.Keyboard.Press(input.KeyM)
		}
	case 'n', 'N':
		if char == 'N' {
			pressWithShift(page, input.KeyN)
		} else {
			page.Keyboard.Press(input.KeyN)
		}
	case 'o', 'O':
		if char == 'O' {
			pressWithShift(page, input.KeyO)
		} else {
			page.Keyboard.Press(input.KeyO)
		}
	case 'p', 'P':
		if char == 'P' {
			pressWithShift(page, input.KeyP)
		} else {
			page.Keyboard.Press(input.KeyP)
		}
	case 'q', 'Q':
		if char == 'Q' {
			pressWithShift(page, input.KeyQ)
		} else {
			page.Keyboard.Press(input.KeyQ)
		}
	case 'r', 'R':
		if char == 'R' {
			pressWithShift(page, input.KeyR)
		} else {
			page.Keyboard.Press(input.KeyR)
		}
	case 's', 'S':
		if char == 'S' {
			pressWithShift(page, input.KeyS)
		} else {
			page.Keyboard.Press(input.KeyS)
		}
	case 't', 'T':
		if char == 'T' {
			pressWithShift(page, input.KeyT)
		} else {
			page.Keyboard.Press(input.KeyT)
		}
	case 'u', 'U':
		if char == 'U' {
			pressWithShift(page, input.KeyU)
		} else {
			page.Keyboard.Press(input.KeyU)
		}
	case 'v', 'V':
		if char == 'V' {
			pressWithShift(page, input.KeyV)
		} else {
			page.Keyboard.Press(input.KeyV)
		}
	case 'w', 'W':
		if char == 'W' {
			pressWithShift(page, input.KeyW)
		} else {
			page.Keyboard.Press(input.KeyW)
		}
	case 'x', 'X':
		if char == 'X' {
			pressWithShift(page, input.KeyX)
		} else {
			page.Keyboard.Press(input.KeyX)
		}
	case 'y', 'Y':
		if char == 'Y' {
			pressWithShift(page, input.KeyY)
		} else {
			page.Keyboard.Press(input.KeyY)
		}
	case 'z', 'Z':
		if char == 'Z' {
			pressWithShift(page, input.KeyZ)
		} else {
			page.Keyboard.Press(input.KeyZ)
		}
	case ' ':
		page.Keyboard.Press(input.Space)
	case '0':
		page.Keyboard.Press(input.Digit0)
	case '1':
		page.Keyboard.Press(input.Digit1)
	case '2':
		page.Keyboard.Press(input.Digit2)
	case '3':
		page.Keyboard.Press(input.Digit3)
	case '4':
		page.Keyboard.Press(input.Digit4)
	case '5':
		page.Keyboard.Press(input.Digit5)
	case '6':
		page.Keyboard.Press(input.Digit6)
	case '7':
		page.Keyboard.Press(input.Digit7)
	case '8':
		page.Keyboard.Press(input.Digit8)
	case '9':
		page.Keyboard.Press(input.Digit9)
	default:
		// For other characters, fall back to typing the entire string
		// This might not work in older rod versions, but it's a fallback
		page.Keyboard.Type([]input.Key{input.Key(char)}...)
	}
}

// pressWithShift presses a key with shift held down for uppercase
func pressWithShift(page *rod.Page, key input.Key) {
	// In older rod, we need to press shift and key together
	// Note: This is a simplified version - might need adjustment
	page.Keyboard.Press(input.ShiftLeft)
	page.Keyboard.Press(key)
}
