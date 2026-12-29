"""The 3D half of the Google Play pictures, drawn with Blender (Cycles).

    python3 -m venv /tmp/bl && /tmp/bl/bin/pip install bpy==5.2.6 pillow
    /tmp/bl/bin/python docs/store/google-play/scenes.py SCREENS OUT [name ...] [--quick]

SCREENS is the folder STORE_DIR filled (make.mjs says how); OUT gets one
picture per scene, without words: make.mjs puts those on. Everything in the
scenes is modelled here, so there is nothing to license.
"""
import math
import os
import random
import sys

import bpy
from mathutils import Vector
from PIL import Image, ImageDraw, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
FONTS = os.path.join(HERE, "../../../mobile/assets/fonts")
args = [a for a in sys.argv[1:] if not a.startswith("--")]
SCREENS, OUT, ONLY = args[0], os.path.abspath(args[1]), args[2:]
QUICK = "--quick" in sys.argv
os.makedirs(OUT, exist_ok=True)

PINE, LIME, CREAM, WHITE = "#0D3B2E", "#C8F169", "#F3EFE6", "#FFFFFF"
DEEP = "#0A3D2C"  # pine, as the wall is lit


def lin(h, a=1.0):
    c = [int(h[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    return (*[x / 12.92 if x <= 0.04045 else ((x + 0.055) / 1.055) ** 2.4 for x in c], a)


# --- the phone's screen: the app's own, under a status bar -----------------

def screen(name, ground=None):
    """The app's screen at 1170 wide, a status bar's room over it in the
    colour of its own top row, cut to a phone's height."""
    w, h, bar = 1170, 2532, 132
    im = Image.open(os.path.join(SCREENS, name + ".png")).convert("RGB")
    if im.width != w:
        im = im.resize((w, round(im.height * w / im.width)), Image.LANCZOS)
    out = Image.new("RGB", (w, h), ground or "#FFFFFF")
    out.paste(im.crop((0, 0, w, 1)).resize((w, bar)), (0, 0))
    out.paste(im, (0, bar))
    r, g, b = im.getpixel((w // 2, 0))
    ink = "#FFFFFF" if (r * 3 + g * 6 + b) / 10 < 130 else "#111B16"
    d = ImageDraw.Draw(out)
    f = ImageFont.truetype(os.path.join(FONTS, "Inter-latin.ttf"), 46)
    f.set_variation_by_axes([600]) if len(f.get_variation_axes()) == 1 else f.set_variation_by_axes([14, 600])
    d.text((96, 46), "9:41", font=f, fill=ink)
    for i in range(4):  # the signal
        d.rounded_rectangle((890 + i * 17, 84 - 10 - i * 8, 890 + i * 17 + 11, 84), 3, fill=ink)
    d.rounded_rectangle((984, 52, 1050, 84), 10, outline=ink, width=4)  # the battery
    d.rounded_rectangle((990, 58, 1036, 78), 5, fill=ink)
    d.rounded_rectangle((1053, 62, 1058, 74), 2, fill=ink)
    p = os.path.join(OUT, f"_screen-{name}.png")
    out.save(p)
    return p


# --- materials --------------------------------------------------------------

def mat(color, rough=0.38, metal=0.0, coat=0.25, name="m"):
    m = bpy.data.materials.new(name)
    m.use_nodes = True
    b = m.node_tree.nodes["Principled BSDF"]
    b.inputs["Base Color"].default_value = lin(color)
    b.inputs["Roughness"].default_value = rough
    b.inputs["Metallic"].default_value = metal
    b.inputs["Coat Weight"].default_value = coat
    b.inputs["Coat Roughness"].default_value = 0.15
    return m


def picture(path):
    """A lit screen: its colours as they are, with a little of the room."""
    m = bpy.data.materials.new("screen")
    m.use_nodes = True
    n, l = m.node_tree.nodes, m.node_tree.links
    n.clear()
    tex = n.new("ShaderNodeTexImage")
    tex.image = bpy.data.images.load(path)
    tex.interpolation = "Cubic"
    em = n.new("ShaderNodeEmission")
    gloss = n.new("ShaderNodeBsdfGlossy")
    gloss.inputs["Roughness"].default_value = 0.12
    mix = n.new("ShaderNodeMixShader")
    mix.inputs[0].default_value = 0.025
    out = n.new("ShaderNodeOutputMaterial")
    l.new(tex.outputs[0], em.inputs[0])
    l.new(em.outputs[0], mix.inputs[1])
    l.new(gloss.outputs[0], mix.inputs[2])
    l.new(mix.outputs[0], out.inputs[0])
    return m


# --- shapes (all face the camera, which looks along +Y) ----------------------

def add(ob, m=None, parent=None, smooth=True):
    bpy.context.scene.collection.objects.link(ob)
    if m:
        ob.data.materials.append(m)
    if parent:
        ob.parent = parent
    if smooth and ob.type == "MESH":
        for p in ob.data.polygons:
            p.use_smooth = True
    return ob


def empty(loc=(0, 0, 0), rot=(0, 0, 0), scale=1.0):
    e = bpy.data.objects.new("group", None)
    bpy.context.scene.collection.objects.link(e)
    e.location, e.scale = loc, (scale,) * 3
    e.rotation_euler = [math.radians(a) for a in rot]
    return e


def outline(w, h, r, n=20):
    """A rounded rectangle's points, in (x, z)."""
    pts = []
    for cx, cz, a0 in ((w / 2 - r, h / 2 - r, 0), (-w / 2 + r, h / 2 - r, 90), (-w / 2 + r, -h / 2 + r, 180), (w / 2 - r, -h / 2 + r, 270)):
        for i in range(n + 1):
            a = math.radians(a0 + 90 * i / n)
            pts.append((cx + r * math.cos(a), cz + r * math.sin(a)))
    return pts


def slab(pts, depth, m, parent=None, y=0.0, bevel=0.0, holes=()):
    """Points in (x, z) made solid, its front at y, its edges rounded."""
    c = bpy.data.curves.new("slab", "CURVE")
    c.dimensions, c.fill_mode = "2D", "BOTH"
    for ring in (pts, *holes):
        s = c.splines.new("POLY")
        s.points.add(len(ring) - 1)
        for p, (x, z) in zip(s.points, ring):
            p.co = (x, z, 0, 1)
        s.use_cyclic_u = True
    c.extrude = max(depth / 2 - bevel, 0.0)
    c.bevel_depth, c.bevel_resolution, c.offset = bevel, 6, -bevel
    ob = bpy.data.objects.new("slab", c)
    ob.rotation_euler = (math.pi / 2, 0, 0)
    ob.location = (0, y + depth / 2, 0)
    return add(ob, m, parent)


def tube(pts, r, m, parent=None, cyclic=False, smooth=True):
    c = bpy.data.curves.new("tube", "CURVE")
    c.dimensions, c.bevel_depth, c.bevel_resolution, c.use_fill_caps = "3D", r, 10, True
    s = c.splines.new("POLY")
    s.points.add(len(pts) - 1)
    for p, co in zip(s.points, pts):
        p.co = (*co, 1)
    s.use_cyclic_u = cyclic
    if smooth:
        s.use_smooth = True
    ob = add(bpy.data.objects.new("tube", c), m, parent)
    if not cyclic:
        for co in (pts[0], pts[-1]):
            ball(r, m, parent, co)
    return ob


def ball(r, m, parent=None, loc=(0, 0, 0), scale=(1, 1, 1)):
    bpy.ops.mesh.primitive_uv_sphere_add(segments=64, ring_count=32, radius=r, location=loc)
    ob = bpy.context.object
    ob.scale = scale
    ob.data.materials.append(m)
    for p in ob.data.polygons:
        p.use_smooth = True
    ob.parent = parent
    return ob


def lathe(profile, m, parent=None, n=96):
    """A (radius, height) profile turned round Z."""
    v, f = [], []
    for r, z in profile:
        for i in range(n):
            a = 2 * math.pi * i / n
            v.append((r * math.cos(a), r * math.sin(a), z))
    for k in range(len(profile) - 1):
        for i in range(n):
            j = (i + 1) % n
            f.append((k * n + i, k * n + j, (k + 1) * n + j, (k + 1) * n + i))
    me = bpy.data.meshes.new("lathe")
    me.from_pydata(v, [], f)
    return add(bpy.data.objects.new("lathe", me), m, parent)


def box(size, m, parent=None, loc=(0, 0, 0), bevel=0.03):
    bpy.ops.mesh.primitive_cube_add(size=1, location=loc)
    ob = bpy.context.object
    ob.scale = size
    bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
    b = ob.modifiers.new("b", "BEVEL")
    b.width, b.segments = bevel, 6
    for p in ob.data.polygons:
        p.use_smooth = True
    ob.data.materials.append(m)
    ob.parent = parent
    return ob


# --- things -----------------------------------------------------------------

def phone(shot, loc=(0, 0, 0), rot=(0, 0, 0), scale=1.0, ground=None, body="#0E1412"):
    g = empty(loc, rot, scale)
    w, h, r, deep = 1.08, 2.29, 0.165, 0.105
    slab(outline(w, h, r), deep, mat(body, 0.28, 0.85, 0.5), g, 0, 0.032)
    slab(outline(w - 0.03, h - 0.03, r - 0.015), 0.006, mat("#020403", 0.12, 0, 1.0), g, -0.003, 0.002)
    # the screen, a flat piece with its picture laid over it
    sw, sh = w - 0.075, h - 0.075
    pts = outline(sw, sh, r - 0.037, 24)
    me = bpy.data.meshes.new("screen")
    me.from_pydata([(x, -0.0042, z) for x, z in pts], [], [tuple(range(len(pts)))])
    uv = me.uv_layers.new()
    for lp in me.loops:
        x, z = pts[lp.vertex_index]
        uv.data[lp.index].uv = (x / sw + 0.5, z / sh + 0.5)
    add(bpy.data.objects.new("screen", me), picture(screen(shot, ground)), g, False)
    ball(0.021, mat("#050706", 0.1, 0, 1), g, (0, -0.004, h / 2 - 0.082), (1, 0.12, 1))
    for z, s in ((0.42, 0.24), (0.1, 0.14)):  # the side keys
        box((0.016, 0.035, s), mat(body, 0.3, 0.85), g, (w / 2 + 0.004, deep / 2, z), 0.006)
    return g


def coin(loc, rot=(0, 0, 0), scale=1.0, color=LIME, ink="#7FA82B"):
    g = empty(loc, rot, scale)
    m, k = mat(color, 0.3, 0.15, 0.6), mat(ink, 0.35, 0.1, 0.4)
    circle = lambda r: [(r * math.cos(2 * math.pi * i / 96), r * math.sin(2 * math.pi * i / 96)) for i in range(96)]
    slab(circle(0.2), 0.06, m, g, 0, 0.014)
    slab(circle(0.2), 0.02, m, g, -0.012, 0.007, holes=[circle(0.165)[::-1]])
    # the naira: an N with two bars across it
    t = 0.019
    tube([(-0.062, -0.004, -0.085), (-0.062, -0.004, 0.085)], t, k, g, smooth=False)
    tube([(0.062, -0.004, -0.085), (0.062, -0.004, 0.085)], t, k, g, smooth=False)
    tube([(-0.062, -0.004, 0.085), (0.062, -0.004, -0.085)], t, k, g, smooth=False)
    for z in (0.022, -0.022):
        tube([(-0.105, -0.008, z), (0.105, -0.008, z)], 0.0115, k, g, smooth=False)
    return g


def taskiem_t(loc, rot=(0, 0, 0), scale=1.0, color=LIME, dot=WHITE):
    """The brand's own mark (docs/brand/relay/mark.svg), made round."""
    g = empty(loc, rot, scale)
    m = mat(color, 0.25, 0, 0.8)
    q = lambda x, y: ((x - 52) / 50, 0, (48 - y) / 50)
    curve = [q(42, 22), q(42, 58)]
    for i in range(1, 25):
        t = i / 24
        curve.append(q((1 - t) ** 2 * 42 + 2 * (1 - t) * t * 42 + t * t * 58, (1 - t) ** 2 * 58 + 2 * (1 - t) * t * 74 + t * t * 74))
    curve.append(q(64, 74))
    tube(curve, 0.11, m, g)
    tube([q(27, 40), q(61, 40)], 0.11, m, g)
    ball(0.14, mat(dot, 0.25, 0, 0.8), g, q(80, 74))
    return g


def bubble(loc, rot=(0, 0, 0), scale=1.0, color=LIME, ink=PINE, right=False):
    g = empty(loc, rot, scale)
    m = mat(color, 0.32, 0, 0.6)
    s = -1 if right else 1
    slab(outline(0.62, 0.42, 0.17), 0.13, m, g, 0, 0.045)
    slab([(-0.24 * s, -0.08), (-0.27 * s, -0.29), (-0.02 * s, -0.17)][::s], 0.1, m, g, 0.015, 0.02)
    for x in (-0.14, 0, 0.14):
        ball(0.04, mat(ink, 0.3), g, (x, -0.005, 0), (1, 0.6, 1))
    return g


def mic(loc, rot=(0, 0, 0), scale=1.0, color=PINE, trim=LIME):
    g = empty(loc, rot, scale)
    head, foot = mat(color, 0.3, 0, 0.7), mat(trim, 0.28, 0, 0.7)
    prof = [(0.0001 + 0.17 * math.sin(math.pi / 2 * i / 20), 0.36 + 0.17 * math.cos(math.pi / 2 * i / 20)) for i in range(21)]
    lathe(prof + [(0.17, 0.02)], head, g)
    lathe([(0.17, 0.02)] + [(0.17 * math.cos(math.pi / 2 * i / 20), 0.02 - 0.17 * math.sin(math.pi / 2 * i / 20)) for i in range(1, 21)], head, g)
    lathe([(0.176, 0.13), (0.182, 0.14), (0.182, 0.17), (0.176, 0.18)], foot, g)
    for z in (0.25, 0.32, 0.39):
        lathe([(0.171 if z < 0.37 else 0.168, z - 0.006), (0.176 if z < 0.37 else 0.172, z), (0.171 if z < 0.37 else 0.168, z + 0.006)], foot, g)
    tube([(0.27 * math.cos(a), 0, 0.03 - 0.27 * math.sin(a)) for a in [math.pi * i / 40 for i in range(41)]], 0.028, foot, g)
    tube([(0, 0, -0.24), (0, 0, -0.42)], 0.028, foot, g)
    tube([(-0.15, 0, -0.43), (0.15, 0, -0.43)], 0.034, foot, g)
    return g


def bag(loc, rot=(0, 0, 0), scale=1.0, color=LIME, ink=PINE):
    g = empty(loc, rot, scale)
    m = mat(color, 0.45, 0, 0.2)
    w, h, d = 0.31, 0.62, 0.13
    v = [(-w, -d, 0), (w, -d, 0), (w, d, 0), (-w, d, 0), (-w * 0.9, -d * 0.8, h), (w * 0.9, -d * 0.8, h), (w * 0.9, d * 0.8, h), (-w * 0.9, d * 0.8, h)]
    me = bpy.data.meshes.new("bag")
    me.from_pydata(v, [], [(0, 3, 2, 1), (0, 1, 5, 4), (1, 2, 6, 5), (2, 3, 7, 6), (3, 0, 4, 7)])
    ob = add(bpy.data.objects.new("bag", me), m, g, False)
    s = ob.modifiers.new("s", "SOLIDIFY")
    s.thickness = 0.02
    b = ob.modifiers.new("b", "BEVEL")
    b.width, b.segments = 0.022, 5
    for y in (-d * 0.8 - 0.004, d * 0.8 - 0.02):
        tube([(0.13 * math.cos(a), y, h - 0.05 + 0.24 * math.sin(a)) for a in [math.pi * i / 30 for i in range(31)]], 0.016, mat(ink, 0.4), g)
    tt = taskiem_t((0.0, -d - 0.012, h * 0.47), (-4, 0, 0), 0.24, ink, ink)
    tt.parent = g
    return g


def parcel(loc, rot=(0, 0, 0), scale=1.0, color="#D9A870", tape=LIME):
    g = empty(loc, rot, scale)
    box((0.5, 0.5, 0.42), mat(color, 0.6, 0, 0.05), g, (0, 0, 0), 0.02)
    box((0.12, 0.506, 0.426), mat(tape, 0.35, 0, 0.4), g, (0, 0, 0), 0.02)
    box((0.13, 0.01, 0.09), mat(WHITE, 0.5), g, (0.155, -0.25, -0.11), 0.004)
    return g


def receipt(loc, rot=(0, 0, 0), scale=1.0, color=WHITE, ink=PINE, accent="#2F9E62"):
    g = empty(loc, rot, scale)
    w, h, nx, nz = 0.46, 0.72, 23, 40
    bend = lambda z: 0.055 * math.sin((z / h + 0.5) * math.pi * 1.5)
    v, f = [], []
    for k in range(nz + 1):
        for i in range(nx + 1):
            x, z = -w / 2 + w * i / nx, h / 2 - h * k / nz
            if k == nz:
                z -= 0.028 * (i % 2)
            v.append((x, bend(z), z))
    for k in range(nz):
        for i in range(nx):
            a = k * (nx + 1) + i
            f.append((a, a + nx + 1, a + nx + 2, a + 1))
    me = bpy.data.meshes.new("receipt")
    me.from_pydata(v, [], f)
    ob = add(bpy.data.objects.new("receipt", me), mat(color, 0.55, 0, 0.1), g)
    s = ob.modifiers.new("s", "SOLIDIFY")
    s.thickness = 0.008
    def line(x0, x1, z, r, m):
        tube([(x0, bend(z) - 0.006, z), (x1, bend(z) - 0.006, z)], r, m, g, smooth=False)
    k, soft, a = mat(ink, 0.5), mat("#B9C4BC", 0.6), mat(accent, 0.4)
    line(-0.16, 0.02, 0.27, 0.017, k)
    for z, x in ((0.16, 0.0), (0.08, -0.05), (0.0, -0.02)):
        line(-0.16, x, z, 0.01, soft)
        line(0.09, 0.16, z, 0.01, soft)
    line(-0.16, -0.06, -0.13, 0.014, k)
    line(0.05, 0.16, -0.13, 0.014, a)
    return g


def bell(loc, rot=(0, 0, 0), scale=1.0, color="#FFC94A"):
    g = empty(loc, rot, scale)
    m = mat(color, 0.25, 0.2, 0.7)
    lathe([(0.0001, 0.30), (0.06, 0.295), (0.12, 0.265), (0.155, 0.21), (0.17, 0.12), (0.18, 0.02), (0.205, -0.06), (0.25, -0.12), (0.262, -0.145), (0.255, -0.168), (0.2, -0.172), (0.0001, -0.165)], m, g)
    ball(0.055, m, g, (0, 0, -0.19))
    ball(0.042, m, g, (0, 0, 0.325))
    return g


def cap(loc, rot=(0, 0, 0), scale=1.0, color=PINE, trim=LIME):
    g = empty(loc, rot, scale)
    m, t = mat(color, 0.42, 0, 0.35), mat(trim, 0.35, 0, 0.5)
    b = box((0.66, 0.66, 0.04), m, g, (0, 0, 0.1), 0.014)
    b.rotation_euler = (0, 0, math.pi / 4)
    lathe([(0.0001, 0.08), (0.225, 0.08), (0.235, -0.05), (0.23, -0.11), (0.21, -0.112), (0.205, 0.0)], m, g)
    ball(0.03, t, g, (0, 0, 0.13), (1, 1, 0.6))
    tube([(0, 0, 0.128), (0.14, -0.1, 0.13), (0.27, -0.2, 0.125), (0.3, -0.225, 0.09), (0.302, -0.228, -0.06)], 0.011, t, g)
    ball(0.028, t, g, (0.302, -0.228, -0.07))
    lathe_g = empty((0.302, -0.228, -0.16))
    lathe_g.parent = g
    lathe([(0.02, 0.08), (0.028, 0.03), (0.034, -0.05), (0.0001, -0.05)], t, lathe_g)
    return g


def pill(loc, rot=(0, 0, 0), scale=1.0, color=LIME):
    """A tick in a round: done."""
    g = empty(loc, rot, scale)
    c = [(0.19 * math.cos(2 * math.pi * i / 96), 0.19 * math.sin(2 * math.pi * i / 96)) for i in range(96)]
    slab(c, 0.09, mat(color, 0.3, 0, 0.6), g, 0, 0.03)
    tube([(-0.08, -0.012, 0.0), (-0.02, -0.012, -0.06), (0.09, -0.012, 0.065)], 0.023, mat(WHITE, 0.3), g, smooth=False)
    return g


# --- the room ----------------------------------------------------------------

def room(w, h, ground, view=3.0, key=1.0, lift=0.0):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    sc = bpy.context.scene
    sc.render.engine = "CYCLES"
    sc.cycles.device = "CPU"
    sc.cycles.samples = 24 if QUICK else 72
    sc.cycles.use_denoising = True
    sc.cycles.denoiser = "OPENIMAGEDENOISE"
    sc.cycles.max_bounces = 6
    sc.view_settings.view_transform = "Standard"
    k = 0.4 if QUICK else 1
    sc.render.resolution_x, sc.render.resolution_y = round(w * k), round(h * k)
    sc.render.image_settings.file_format = "PNG"
    sc.world = bpy.data.worlds.new("w")
    sc.world.use_nodes = True
    sc.world.node_tree.nodes["Background"].inputs[0].default_value = lin("#F4FAF2")
    sc.world.node_tree.nodes["Background"].inputs[1].default_value = 0.55
    # the camera, far and long, so a phone keeps its shape
    cam = bpy.data.cameras.new("cam")
    ob = bpy.data.objects.new("cam", cam)
    sc.collection.objects.link(ob)
    dist = 9.0
    ob.location, ob.rotation_euler = (0, -dist, 0), (math.pi / 2, 0, 0)
    cam.sensor_fit = "VERTICAL"
    cam.angle = 2 * math.atan(view / 2 / dist)
    sc.camera = ob
    # the wall
    bpy.ops.mesh.primitive_plane_add(size=30, location=(0, 0.85, 0), rotation=(math.pi / 2, 0, 0))
    wall = mat(ground, 1, 0, 0)  # no shine, so its colour stays deep
    wall.node_tree.nodes["Principled BSDF"].inputs["Specular IOR Level"].default_value = 0
    bpy.context.object.data.materials.append(wall)
    def light(loc, size, power, color="#FFFFFF"):
        d = bpy.data.lights.new("l", "AREA")
        d.size, d.energy, d.color = size, power * key, lin(color)[:3]
        o = bpy.data.objects.new("l", d)
        sc.collection.objects.link(o)
        o.location = loc
        o.rotation_euler = (Vector((0, 0, 0)) - Vector(loc)).to_track_quat("-Z", "Y").to_euler()
    light((-3.2, -4.2, 4.2), 2.2, 260, "#FFF8EC")
    light((4.0, -3.0, 0.5), 3.0, 60, "#EAF6FF")
    light((2.2, -0.6, 3.4), 1.2, 60)


def shoot(name):
    p = os.path.join(OUT, name + ".png")
    bpy.context.scene.render.filepath = p
    bpy.ops.render.render(write_still=True)
    print("drawn", name, flush=True)


# --- the pictures ------------------------------------------------------------

def s1():  # the day
    room(1080, 1920, DEEP)
    phone("today-light", (0, 0, -0.52), (3, 0, -9), 1.0)
    coin((-0.62, -0.5, 0.42), (12, 14, 24), 0.95)
    coin((0.68, -0.42, -0.62), (-10, -16, -28), 0.8)
    taskiem_t((0.57, -0.35, 0.55), (0, 8, -14), 0.27)
    coin((-0.7, 0.3, -1.12), (24, 30, 30), 0.62)


def s2():  # asked by voice
    room(1080, 1920, LIME)
    phone("voice-answer-light", (-0.05, 0, -0.5), (3, 2.5, 10), 1.0)
    mic((0.6, -0.55, -1.12), (-6, 12, 0), 0.8)
    bubble((-0.58, -0.42, 0.6), (0, -8, 16), 0.58, WHITE)
    ball(0.075, mat(PINE, 0.3), None, (0.66, 0.1, 0.46))
    ball(0.045, mat(WHITE, 0.3), None, (-0.72, -0.2, -0.72))


def s3():  # orders
    room(1080, 1920, CREAM, key=0.85)
    phone("orders-light", (0, 0, -0.52), (3, 0, -10), 1.0)
    parcel((-0.66, -0.5, -1.3), (14, -6, 34), 0.72)
    parcel((0.66, -0.4, 0.34), (18, 14, -28), 0.5)
    pill((0.68, -0.42, -1.06), (0, 10, -16), 0.9, "#2F9E62")
    bubble((-0.6, -0.3, 0.52), (0, -10, 18), 0.5)


def s4():  # the shop
    room(1080, 1920, "#FFC7A3", key=0.9)
    phone("shop-light", (0.03, 0, -0.5), (3, -2.5, 10), 1.0)
    bag((-0.6, -0.5, -1.56), (4, -8, 18), 0.82, PINE, LIME)
    coin((0.66, -0.35, 0.44), (10, -12, -24), 0.68)
    ball(0.08, mat("#E8553B", 0.3), None, (0.7, -0.3, -0.86))
    ball(0.05, mat(PINE, 0.3), None, (-0.68, 0.0, 0.44))


def s5():  # money
    room(1080, 1920, DEEP)
    phone("money-light", (0, 0, -0.52), (3, 0, -10), 1.0)
    coin((0.66, -0.5, -1.26), (10, -14, -24), 1.0)
    coin((0.7, -0.35, -0.62), (-8, -18, 20), 0.62)
    coin((-0.66, -0.3, 0.46), (10, 14, 26), 0.72)
    ball(0.05, mat(WHITE, 0.3), None, (-0.7, -0.2, -0.9))


def s6():  # who owes you
    room(1080, 1920, "#FFE08A", key=0.88)
    phone("store-who-owes", (-0.02, 0, -0.5), (3, 2.5, 10), 1.0, "#FFFFFF")
    receipt((0.7, -0.5, -0.98), (0, 8, -18), 0.92)
    bell((-0.62, -0.4, 0.52), (0, -16, 14), 0.72, PINE)
    coin((-0.68, -0.42, -1.14), (12, 12, 26), 0.72)


def s7():  # stock
    room(1080, 1920, "#BFE8D2", key=0.88)
    phone("stock-light", (0, 0, -0.52), (3, 0, -10), 1.0)
    parcel((0.7, -0.45, -1.36), (12, 0, -24), 0.8)
    parcel((0.7, -0.42, -1.0), (12, 0, 14), 0.52, "#0F4A39")
    parcel((-0.66, -0.3, 0.42), (20, -14, 30), 0.5)
    pill((-0.68, -0.42, -1.04), (0, -12, 18), 0.8, "#2F9E62")


def s8():  # schools
    room(1080, 1920, "#CFC4FF", key=0.88)
    phone("school-light", (0, 0, -0.5), (3, 2.5, 10), 1.0)
    cap((-0.52, -0.5, 0.67), (24, -12, 14), 0.68)
    receipt((0.72, -0.46, -1.16), (0, 8, -16), 0.72)
    coin((-0.64, -0.42, -1.06), (12, 12, 26), 0.72)
    ball(0.06, mat("#FFC94A", 0.3), None, (0.7, -0.2, 0.3))


def feature():
    room(1024 * 2, 500 * 2, DEEP, view=1.9)
    phone("today-light", (0.86, 0.02, -0.3), (4, -4, -17), 0.92)
    phone("shop-light", (1.6, 0.3, -0.36), (4, -4, -17), 0.82)
    coin((0.22, -0.4, -0.62), (12, 14, 26), 0.8)
    ball(0.05, mat(WHITE, 0.3), None, (0.14, -0.2, 0.2))
    bubble((0.36, -0.3, 0.66), (0, -8, 18), 0.5)
    bag((1.5, -0.4, -1.02), (4, 6, -14), 0.72, LIME, PINE)


scenes = {"1": s1, "2": s2, "3": s3, "4": s4, "5": s5, "6": s6, "7": s7, "8": s8, "feature": feature}
for n, f in scenes.items():
    if not ONLY or n in ONLY:
        f()
        shoot(n)
