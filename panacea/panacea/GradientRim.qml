pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Shapes

// A rounded-rectangle outline stroked with the same three-stop diagonal gradient
// Hyprland uses for window borders. Drawn with Shapes because QtQuick's Gradient
// cannot do anything but horizontal or vertical.
Item {
    id: rim

    property real radius: 22
    property real thickness: 2
    property color colorA: "#50c9c3"
    property color colorB: "#7aa2f7"
    property color colorC: "#997de1"

    readonly property real inset: rim.thickness / 2
    readonly property real r: Math.max(0, rim.radius - rim.inset)

    Shape {
        anchors.fill: parent
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeWidth: rim.thickness
            strokeColor: "transparent"
            strokeGradient: LinearGradient {
                x1: 0
                y1: 0
                x2: rim.width
                y2: rim.height
                GradientStop { position: 0.0; color: rim.colorA }
                GradientStop { position: 0.5; color: rim.colorB }
                GradientStop { position: 1.0; color: rim.colorC }
            }
            fillColor: "transparent"

            startX: rim.inset + rim.r
            startY: rim.inset

            PathLine { x: rim.width - rim.inset - rim.r; y: rim.inset }
            PathArc {
                x: rim.width - rim.inset; y: rim.inset + rim.r
                radiusX: rim.r; radiusY: rim.r
                direction: PathArc.Clockwise
            }
            PathLine { x: rim.width - rim.inset; y: rim.height - rim.inset - rim.r }
            PathArc {
                x: rim.width - rim.inset - rim.r; y: rim.height - rim.inset
                radiusX: rim.r; radiusY: rim.r
                direction: PathArc.Clockwise
            }
            PathLine { x: rim.inset + rim.r; y: rim.height - rim.inset }
            PathArc {
                x: rim.inset; y: rim.height - rim.inset - rim.r
                radiusX: rim.r; radiusY: rim.r
                direction: PathArc.Clockwise
            }
            PathLine { x: rim.inset; y: rim.inset + rim.r }
            PathArc {
                x: rim.inset + rim.r; y: rim.inset
                radiusX: rim.r; radiusY: rim.r
                direction: PathArc.Clockwise
            }
        }
    }
}
