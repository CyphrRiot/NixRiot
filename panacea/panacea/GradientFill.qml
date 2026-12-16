pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Shapes

// A rounded rectangle filled with the same three-stop diagonal gradient the
// window borders use, for primary buttons.
Item {
    id: fill

    property real radius: 12
    property color colorA: "#50c9c3"
    property color colorB: "#7aa2f7"
    property color colorC: "#997de1"

    readonly property real r: Math.max(0, Math.min(fill.radius, Math.min(fill.width, fill.height) / 2))

    Shape {
        anchors.fill: parent
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeWidth: 0
            fillGradient: LinearGradient {
                x1: 0
                y1: 0
                x2: fill.width
                y2: fill.height
                GradientStop { position: 0.0; color: fill.colorA }
                GradientStop { position: 0.5; color: fill.colorB }
                GradientStop { position: 1.0; color: fill.colorC }
            }

            startX: fill.r
            startY: 0

            PathLine { x: fill.width - fill.r; y: 0 }
            PathArc {
                x: fill.width; y: fill.r
                radiusX: fill.r; radiusY: fill.r
                direction: PathArc.Clockwise
            }
            PathLine { x: fill.width; y: fill.height - fill.r }
            PathArc {
                x: fill.width - fill.r; y: fill.height
                radiusX: fill.r; radiusY: fill.r
                direction: PathArc.Clockwise
            }
            PathLine { x: fill.r; y: fill.height }
            PathArc {
                x: 0; y: fill.height - fill.r
                radiusX: fill.r; radiusY: fill.r
                direction: PathArc.Clockwise
            }
            PathLine { x: 0; y: fill.r }
            PathArc {
                x: fill.r; y: 0
                radiusX: fill.r; radiusY: fill.r
                direction: PathArc.Clockwise
            }
        }
    }
}
