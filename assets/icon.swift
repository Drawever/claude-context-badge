// Draws the app icon: a dark sidebar with three session rows, each ending in a colored context badge.
//   swift assets/icon.swift out.png   (1024×1024)
import AppKit

let size: CGFloat = 1024
let out = CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : "icon.png"

func color(_ hex: UInt32, _ a: CGFloat = 1) -> NSColor {
    NSColor(srgbRed: CGFloat((hex >> 16) & 0xff) / 255, green: CGFloat((hex >> 8) & 0xff) / 255,
            blue: CGFloat(hex & 0xff) / 255, alpha: a)
}

let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: Int(size), pixelsHigh: Int(size),
                           bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
                           colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
NSGraphicsContext.saveGraphicsState()
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)

// macOS icon grid: 824×824 body, centered, continuous-corner radius ≈ 185.
let body = NSRect(x: 100, y: 100, width: 824, height: 824)
let shape = NSBezierPath(roundedRect: body, xRadius: 185, yRadius: 185)

// drop shadow
NSGraphicsContext.saveGraphicsState()
let shadow = NSShadow()
shadow.shadowColor = NSColor.black.withAlphaComponent(0.35)
shadow.shadowBlurRadius = 28
shadow.shadowOffset = NSSize(width: 0, height: -12)
shadow.set()
color(0x1c1c22).setFill()
shape.fill()
NSGraphicsContext.restoreGraphicsState()

// body gradient + hairline
NSGradient(starting: color(0x34343f), ending: color(0x17171c))!.draw(in: shape, angle: -90)
color(0xffffff, 0.10).setStroke()
shape.lineWidth = 3
shape.stroke()

// three sidebar rows
let rows: [(title: CGFloat, badge: UInt32, selected: Bool)] = [
    (300, 0x3b82f6, false),
    (250, 0xf59e0b, true),
    (330, 0xef4444, false),
]
let rowH: CGFloat = 150, gap: CGFloat = 52
let top = body.maxY - 178
for (i, r) in rows.enumerated() {
    let y = top - CGFloat(i) * (rowH + gap) - rowH
    let row = NSRect(x: body.minX + 64, y: y, width: body.width - 128, height: rowH)
    if r.selected {
        color(0xffffff, 0.08).setFill()
        NSBezierPath(roundedRect: row, xRadius: 40, yRadius: 40).fill()
    }
    // title placeholder
    color(0xffffff, r.selected ? 0.55 : 0.32).setFill()
    NSBezierPath(roundedRect: NSRect(x: row.minX + 44, y: row.midY - 15, width: r.title - 110, height: 30),
                 xRadius: 15, yRadius: 15).fill()
    // badge pill
    let pill = NSRect(x: row.maxX - 44 - 250, y: row.midY - 46, width: 250, height: 92)
    let p = NSBezierPath(roundedRect: pill, xRadius: 46, yRadius: 46)
    color(r.badge, 0.28).setFill(); p.fill()
    color(r.badge, 0.75).setStroke(); p.lineWidth = 3; p.stroke()
    color(r.badge).setFill()
    NSBezierPath(ovalIn: NSRect(x: pill.minX + 26, y: pill.midY - 20, width: 40, height: 40)).fill()
    color(0xffffff, 0.85).setFill()
    NSBezierPath(roundedRect: NSRect(x: pill.minX + 88, y: pill.midY - 12, width: 128, height: 24),
                 xRadius: 12, yRadius: 12).fill()
}

NSGraphicsContext.restoreGraphicsState()
try! rep.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: out))
print("wrote \(out)")
