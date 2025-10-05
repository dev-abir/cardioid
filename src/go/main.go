package main

import (
	_ "embed"
	"fmt"
	"log"
	"math"
	"runtime"

	"github.com/go-gl/gl/v4.6-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const (
	MIN_WINDOW_W   = 800
	MIN_WINDOW_H   = MIN_WINDOW_W
	NUM_POINTS     = 500
	CIRCLE_RADIUS  = MIN_WINDOW_W
	DAMPING_FACTOR = 0.6
)

// Embedding shader files into the binary
//go:embed cardioid.vert
var vertexShaderSource string

//go:embed cardioid.frag
var fragmentShaderSource string

func init() {
	// This is needed to arrange that main() runs on main thread.
	// See documentation for functions that are only allowed to be called from the main thread.
	runtime.LockOSThread()
}

func main() {
	err := glfw.Init()
	if err != nil {
		panic(err)
	}
	defer glfw.Terminate()

	// fmt.Println("vert", vertexShaderSource)
	// fmt.Println("frag", fragmentShaderSource)

	// glfw.WindowHint(glfw.Resizable, glfw.False)
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
	glfw.WindowHint(glfw.Samples, 8)

	window_w := MIN_WINDOW_W
	window_h := MIN_WINDOW_H

	window, err := glfw.CreateWindow(window_w, window_h, "Cardioid", nil, nil)
	if err != nil {
		panic(err)
	}

	window.MakeContextCurrent()
	window.SetSizeLimits(MIN_WINDOW_W, MIN_WINDOW_H, glfw.DontCare, glfw.DontCare)
	window.SetKeyCallback(keyCallback)

	glfw.SwapInterval(1)

	if err := gl.Init(); err != nil {
		panic(err)
	}

	version := gl.GoStr(gl.GetString(gl.VERSION))
	fmt.Println("OpenGL version", version)

	gl.Enable(gl.MULTISAMPLE)

	window.SetSizeCallback(func(window *glfw.Window, width, height int) {
		window_w = width
		window_h = height
		gl.Viewport(0, 0, int32(window_w), int32(window_h))
	})

	// vertices := make([]float32, NUM_POINTS*2) // 2 coordinates per point (x, y)
	var vertices [NUM_POINTS * 2]float32

	// Initialize angles and points
	angle := float32(0.1)
	update := float32(2.0 * math.Pi / float64(NUM_POINTS))
	for i := range NUM_POINTS {
		// Store the angle in the x component and if it's a destination point in y component
		vertices[i*2] = angle
		vertices[i*2+1] = float32(i % 2) // Alternating between 0 and 1 for point type

		angle += update
	}

	// Load shaders
	program, err := newShaderProgram(vertexShaderSource, fragmentShaderSource)
	if err != nil {
		log.Fatal("Shader loading failed:", err)
	}
	defer gl.DeleteProgram(program)

	// Get uniform locations
	uRadius := gl.GetUniformLocation(program, gl.Str("u_radius\x00"))
	uWindow := gl.GetUniformLocation(program, gl.Str("u_window\x00"))
	uTime := gl.GetUniformLocation(program, gl.Str("u_time\x00"))

	// Set up buffer and vertex array object (VAO)
	var vbo, vao uint32
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(vertices)*4, gl.Ptr(&vertices[0]), gl.STATIC_DRAW)

	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)

	// Position attribute
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 2*4, 0)
	gl.EnableVertexAttribArray(0)

	defer gl.DeleteBuffers(1, &vbo)
	defer gl.DeleteVertexArrays(1, &vao)

	// Time variable for the update
	// var time float32

	for !window.ShouldClose() {
		// gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)

		// TODO: Font rendering

		// Update time
		// time = float32(glfw.GetTime())
		// elapsedTime := time - lastTime
		// lastTime = time

		// Set uniform values
		gl.UseProgram(program)
		gl.Uniform1f(uRadius, CIRCLE_RADIUS)
		gl.Uniform2f(uWindow, float32(window_w), float32(window_h))
		gl.Uniform1f(uTime, float32(glfw.GetTime())*DAMPING_FACTOR)

		// Clear screen
		gl.Clear(gl.COLOR_BUFFER_BIT)

		// Draw the vertices
		gl.BindVertexArray(vao)
		gl.DrawArrays(gl.LINES, 0, int32(NUM_POINTS*2))

		window.SwapBuffers()
		glfw.PollEvents()
	}
}

// Create and compile shaders and program from the embedded source
func newShaderProgram(vertexSource, fragmentSource string) (uint32, error) {
	vertexShader, err := compileShader(vertexSource, gl.VERTEX_SHADER)
	if err != nil {
		return 0, fmt.Errorf("Vert %s", err.Error())
	}
	defer gl.DeleteShader(vertexShader)

	fragmentShader, err := compileShader(fragmentSource, gl.FRAGMENT_SHADER)
	if err != nil {
		return 0, fmt.Errorf("Frag %s", err.Error())
	}
	defer gl.DeleteShader(fragmentShader)

	program := gl.CreateProgram()
	gl.AttachShader(program, vertexShader)
	gl.AttachShader(program, fragmentShader)
	gl.LinkProgram(program)

	var success int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &success)
	if success == gl.FALSE {
		return 0, fmt.Errorf("failed to link shader program")
	}

	gl.DeleteShader(vertexShader)
	gl.DeleteShader(fragmentShader)

	return program, nil
}

// Compile a shader from source code
func compileShader(source string, shaderType uint32) (uint32, error) {
	shader := gl.CreateShader(shaderType)
	csource, free := gl.Strs(source + "\x00") // either terminate with null or pass a length
	var length int32 = int32(len(source))
	gl.ShaderSource(shader, 1, csource, &length)
	free()

	gl.CompileShader(shader)

	var success int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &success)
	if success == gl.FALSE {
		var infoLog [256]byte
		infoLogPtr := gl.Ptr(&infoLog[0])
		gl.GetShaderInfoLog(shader, int32(len(infoLog)), nil, (*uint8)(infoLogPtr))
		return 0, fmt.Errorf("failed to compile shader.\n--- GL Error:\n%s", infoLog)
	}

	return shader, nil
}

// Key callback to close the window on Escape key press
func keyCallback(window *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
	if key == glfw.KeyEscape && action == glfw.Press {
		window.SetShouldClose(true)
	}
}
