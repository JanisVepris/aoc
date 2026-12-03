package geom

import "math"

// Vec2D is a 2D vector with int parts.
// On a grid map X goes right and Y goes down, so "clockwise" in this file
// means clockwise as you see the map on screen.
type Vec2D struct {
	X, Y int
}

// Add adds the vector o to v.
func (v Vec2D) Add(o Vec2D) Vec2D {
	return Vec2D{X: v.X + o.X, Y: v.Y + o.Y}
}

// Sub subtracts the vector o from v.
func (v Vec2D) Sub(o Vec2D) Vec2D {
	return Vec2D{X: v.X - o.X, Y: v.Y - o.Y}
}

// Scale multiplies the vector by a scalar value.
func (v Vec2D) Scale(scalar int) Vec2D {
	return Vec2D{X: v.X * scalar, Y: v.Y * scalar}
}

// Dot returns the dot product of v and o.
// It is 0 when the vectors are perpendicular,
// positive when they are less than 90° apart,
// and negative when they are more than 90° apart.
func (v Vec2D) Dot(o Vec2D) int {
	return v.X*o.X + v.Y*o.Y
}

// Cross returns the 2D cross product of v and o.
// It is 0 when the vectors are collinear,
// positive when o is clockwise from v,
// and negative when o is counter-clockwise from v.
func (v Vec2D) Cross(o Vec2D) int {
	return v.X*o.Y - v.Y*o.X
}

// LengthSquared returns the squared length of the vector.
func (v Vec2D) LengthSquared() int {
	return v.X*v.X + v.Y*v.Y
}

// Length returns the length of the vector as a float64.
func (v Vec2D) Length() float64 {
	return math.Sqrt(float64(v.LengthSquared()))
}

// Rotate90CW rotates the vector 90 degrees clockwise.
// Right → Down → Left → Up → Right.
func (v Vec2D) Rotate90CW() Vec2D {
	return Vec2D{X: -v.Y, Y: v.X}
}

// Rotate90CCW rotates the vector 90 degrees counter-clockwise.
// Right → Up → Left → Down → Right.
func (v Vec2D) Rotate90CCW() Vec2D {
	return Vec2D{X: v.Y, Y: -v.X}
}

// IsInBounds checks if the vector is within the bounds of a grid with dimensions x and y.
func (v Vec2D) IsInBounds(x, y int) bool {
	return v.X >= 0 && v.X < x && v.Y >= 0 && v.Y < y
}

// Vec2DFromPoints creates a vector from two points, p1 and p2.
func Vec2DFromPoints(p1, p2 Point2D) Vec2D {
	return Vec2D{X: p2.X - p1.X, Y: p2.Y - p1.Y}
}

// ToPoint2D converts the vector to a Point2D.
func (v Vec2D) ToPoint2D() Point2D {
	return Point2D(v)
}
