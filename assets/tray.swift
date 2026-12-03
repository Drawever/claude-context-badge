// Draws the Linux and Windows tray icons (the macOS menu bar draws the same glyph natively as a template
// image): a pill with a dot and a line, white for dark panels, with a soft dark edge so it also reads on
// light ones. Writes tray.png / tray-paused.png (64 px, Linux) and tray.ico / tray-paused.ico (Windows:
// 16-64 px, each drawn at its size, stored as PNG).
//   swift assets/tray.swift assets/
import AppKit

let outDir = CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : "."

func draw(alpha: CGFloat, px: Int) -> Data {
    let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: px, pixelsHigh: px, bitsPerSample: 8,
                               samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
                               colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
    let size = CGFloat(px)
    let s: CGFloat = size / 22.0  // the macOS glyph is drawn on a 22×16 grid; scale it up, centered
    let ctx = NSGraphicsContext.current!.cgContext
    ctx.translateBy(x: 0, y: (size - 16 * s) / 2)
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
    return rep.representation(using: .png, properties: [:])!
}

// An .ico holding PNG images (Windows Vista and later read those).
func ico(alpha: CGFloat) -> Data {
    let sizes = [16, 20, 24, 32, 40, 48, 64]
    let pngs = sizes.map { draw(alpha: alpha, px: $0) }
    var out = Data()
    func u16(_ v: Int) { out.append(contentsOf: [UInt8(v & 0xff), UInt8(v >> 8 & 0xff)]) }
    func u32(_ v: Int) { u16(v & 0xffff); u16(v >> 16) }
    u16(0); u16(1); u16(sizes.count)
    var offset = 6 + 16 * sizes.count
    for (px, png) in zip(sizes, pngs) {
        out.append(contentsOf: [UInt8(px), UInt8(px), 0, 0])  // width, height, colors, reserved
        u16(1); u16(32); u32(png.count); u32(offset)          // planes, bits per pixel, size, offset
        offset += png.count
    }
    pngs.forEach { out.append($0) }
    return out
}

func write(_ data: Data, _ file: String) {
    try! data.write(to: URL(fileURLWithPath: outDir + "/" + file))
}

write(draw(alpha: 1, px: 64), "tray.png")
write(draw(alpha: 0.45, px: 64), "tray-paused.png")
write(ico(alpha: 1), "tray.ico")
write(ico(alpha: 0.45), "tray-paused.ico")
print("wrote tray.png, tray-paused.png, tray.ico, tray-paused.ico")
