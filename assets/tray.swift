// Draws the Linux tray icons (the macOS menu bar draws the same glyph natively as a template image):
// a pill with a dot and a line, white for dark panels, with a soft dark edge so it also reads on light ones.
//   swift assets/tray.swift assets/
import AppKit

let outDir = CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : "."

func draw(alpha: CGFloat, to file: String) {
    let px = 64
    let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: px, pixelsHigh: px, bitsPerSample: 8,
                               samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
                               colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
    let s: CGFloat = 64.0 / 22.0  // the macOS glyph is drawn on a 22×16 grid; scale it up, centered
    let ctx = NSGraphicsContext.current!.cgContext
    ctx.translateBy(x: 0, y: (64 - 16 * s) / 2)
    ctx.scaleBy(x: s, y: s)

    func glyph(_ color: NSColor, _ extra: CGFloat) {
        color.set()
        let pill = NSBezierPath(roundedRect: NSRect(x: 1.75, y: 3.25, width: 18.5, height: 9.5), xRadius: 4.75, yRadius: 4.75)
        pill.lineWidth = 1.5 + extra
        pill.stroke()
        let dot = NSBezierPath(ovalIn: NSRect(x: 4.6 - extra / 2, y: 5.6 - extra / 2, width: 4.8 + extra, height: 4.8 + extra))
        dot.fill()
        let line = NSBezierPath()
        line.move(to: NSPoint(x: 11.8, y: 8))
        line.line(to: NSPoint(x: 16.6, y: 8))
        line.lineWidth = 1.6 + extra
        line.lineCapStyle = .round
        line.stroke()
    }
    glyph(NSColor.black.withAlphaComponent(0.35 * alpha), 0.9) // edge
    glyph(NSColor.white.withAlphaComponent(alpha), 0)
    NSGraphicsContext.restoreGraphicsState()
    try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: outDir + "/" + file))
}

draw(alpha: 1, to: "tray.png")
draw(alpha: 0.45, to: "tray-paused.png")
print("wrote tray.png, tray-paused.png")
