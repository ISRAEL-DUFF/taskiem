"""The 3D half of the Google Play pictures, drawn with Blender (Cycles).

    python3 -m venv /tmp/bl && /tmp/bl/bin/pip install bpy==5.2.6 pillow
    /tmp/bl/bin/python docs/store/google-play/scenes.py SCREENS OUT [name ...] [--quick]

SCREENS is the folder STORE_DIR filled (make.mjs says how); OUT gets one
picture per scene, without words or ground: make.mjs puts the green, the
light and the words on. The look is the website's: the app's own screens on
phones, on one deep green, and a line of light where something moves.
Blender draws the phones with a hole for each screen; the app's own picture
is then laid in the hole from its pixels (lay), so its words stay sharp.
Everything is modelled here, so there is nothing to license.
"""
import json
import math
import os
import sys

import bpy
from bpy_extras.object_utils import world_to_camera_view
import numpy as np
from mathutils import Vector
from PIL import Image, ImageDraw, ImageEnhance, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
FONTS = os.path.join(HERE, "../../../mobile/assets/fonts")
args = [a for a in sys.argv[1:] if not a.startswith("--")]
SCREENS, OUT, ONLY = args[0], os.path.abspath(args[1]), args[2:]
QUICK = "--quick" in sys.argv
os.makedirs(OUT, exist_ok=True)

LIME = "#C8F169"
SHOTS = []  # the screens in the scene: (picture, its corners, corner radius, how bright)
MARKS = {}  # where things are in the picture, 0 to 1 from its top left


def lin(h, a=1.0):
    c = [int(h[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    return (*[x / 12.92 if x <= 0.04045 else ((x + 0.055) / 1.055) ** 2.4 for x in c], a)


# --- the phone's screen: the app's own, under a status bar -----------------

def screen(name):
    """The app's screen at 1170 wide, a status bar's room over it in the
    colour of its own top row, cut to a phone's height."""
    w, h, bar = 1170, 2532, 132
    im = Image.open(os.path.join(SCREENS, name + ".png")).convert("RGB")
    if im.width != w:
        im = im.resize((w, round(im.height * w / im.width)), Image.LANCZOS)
    out = Image.new("RGB", (w, h), "#FFFFFF")
    # a sheet over a screen fills it to the foot already: the bar goes over
    # the blurred screen behind it, so its last button is not cut off
    over = name.startswith(("stock-sale", "approve-sheet"))
    out.paste(im, (0, 0 if over else bar))
    out.paste(im.crop((0, 0, w, 1)).resize((w, 176 if over else bar)), (0, 0))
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


def picture(path, strength=1.0):
    """A screen: a hole to the camera, for lay() to fill, and lit with its
    own picture to all else (what the floor reflects)."""
    m = bpy.data.materials.new("screen")
    m.use_nodes = True
    n, l = m.node_tree.nodes, m.node_tree.links
    n.clear()
    tex = n.new("ShaderNodeTexImage")
    tex.image = bpy.data.images.load(path)
    em = n.new("ShaderNodeEmission")
    em.inputs[1].default_value = strength
    ray, hole = n.new("ShaderNodeLightPath"), n.new("ShaderNodeHoldout")
    mix, out = n.new("ShaderNodeMixShader"), n.new("ShaderNodeOutputMaterial")
    l.new(tex.outputs[0], em.inputs[0])
    l.new(ray.outputs["Is Camera Ray"], mix.inputs[0])
    l.new(em.outputs[0], mix.inputs[1])
    l.new(hole.outputs[0], mix.inputs[2])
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

def phone(shot, loc=(0, 0, 0), rot=(0, 0, 0), scale=1.0, dim=1.0):
    g = empty(loc, rot, scale)
    w, h, r, deep = 1.08, 2.29, 0.165, 0.105
    body = mat("#AEBBB3", 0.24, 1.0, 0.0)
    slab(outline(w, h, r), deep, body, g, 0, 0.026)
    slab(outline(w - 0.018, h - 0.018, r - 0.009), 0.006, mat("#020403", 0.12, 0, 1.0), g, -0.003, 0.002)
    # the screen, a flat piece with its picture laid over it
    sw, sh = w - 0.075, h - 0.075
    pts = outline(sw, sh, r - 0.037, 24)
    me = bpy.data.meshes.new("screen")
    me.from_pydata([(x, -0.0042, z) for x, z in pts], [], [tuple(range(len(pts)))])
    uv = me.uv_layers.new()
    for lp in me.loops:
        x, z = pts[lp.vertex_index]
        uv.data[lp.index].uv = (x / sw + 0.5, z / sh + 0.5)
    add(bpy.data.objects.new("screen", me), picture(shown(shot, g, sw, sh, r - 0.037, -0.0042, dim), dim), g, False)
    ball(0.021, mat("#050706", 0.1, 0, 1), g, (0, -0.004, h / 2 - 0.082), (1, 0.12, 1))
    for z, s in ((0.42, 0.24), (0.1, 0.14)):  # the side keys
        box((0.016, 0.035, s), body, g, (w / 2 + 0.004, deep / 2, z), 0.006)
    return g


def sheet(shot, loc, rot, scale, dim):
    """A screen on its own, a sheet of glass standing on the floor."""
    g = empty(loc, rot, scale)
    w, h = 1.0, 1.0 * 2532 / 1170
    pts = outline(w, h, 0.12, 24)
    slab(outline(w + 0.02, h + 0.02, 0.13), 0.04, mat("#C6D3CB", 0.2, 1.0, 0), g, 0, 0.012)
    me = bpy.data.meshes.new("screen")
    me.from_pydata([(x, -0.002, z) for x, z in pts], [], [tuple(range(len(pts)))])
    uv = me.uv_layers.new()
    for lp in me.loops:
        x, z = pts[lp.vertex_index]
        uv.data[lp.index].uv = (x / w + 0.5, z / h + 0.5)
    add(bpy.data.objects.new("screen", me), picture(shown(shot, g, w, h, 0.12, -0.002, dim), dim), g, False)
    return g


def glowing(pts, r, strength, color=LIME):
    m = bpy.data.materials.new("light")
    m.use_nodes = True
    n = m.node_tree.nodes
    n.clear()
    em, out = n.new("ShaderNodeEmission"), n.new("ShaderNodeOutputMaterial")
    em.inputs[0].default_value, em.inputs[1].default_value = lin(color), strength
    m.node_tree.links.new(em.outputs[0], out.inputs[0])
    return tube(pts, r, m)


# --- the room ----------------------------------------------------------------

def room(w, h, view=3.0, dist=6.6, up=0.0):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    SHOTS.clear()
    sc = bpy.context.scene
    sc.render.engine = "CYCLES"
    sc.cycles.device = "CPU"
    sc.cycles.samples = 24 if QUICK else 48
    sc.cycles.use_denoising = True
    sc.cycles.denoiser = "OPENIMAGEDENOISE"
    sc.cycles.max_bounces = 6
    sc.view_settings.view_transform = "Standard"
    k = 0.5 if QUICK else 2  # twice the words' size: as large as Play takes
    sc.render.resolution_x, sc.render.resolution_y = round(w * k), round(h * k)
    sc.render.image_settings.file_format = "PNG"
    sc.render.image_settings.color_mode = "RGBA"
    sc.render.film_transparent = True
    sc.world = bpy.data.worlds.new("w")
    sc.world.use_nodes = True
    sc.world.node_tree.nodes["Background"].inputs[0].default_value = lin("#1F7355")
    sc.world.node_tree.nodes["Background"].inputs[1].default_value = 0.5
    cam = bpy.data.cameras.new("cam")
    ob = bpy.data.objects.new("cam", cam)
    sc.collection.objects.link(ob)
    ob.location = (0, -dist, up)
    ob.rotation_euler = (math.pi / 2 - math.atan(up / dist), 0, 0)
    cam.sensor_fit = "VERTICAL"
    cam.angle = 2 * math.atan(view / 2 / dist)
    sc.camera = ob

    def light(loc, w, h, power, color="#FFFFFF"):
        d = bpy.data.lights.new("l", "AREA")
        d.shape, d.size, d.size_y, d.energy, d.color = "RECTANGLE", w, h, power, lin(color)[:3]
        o = bpy.data.objects.new("l", d)
        sc.collection.objects.link(o)
        o.location = loc
        o.rotation_euler = (Vector((0, 0, 0)) - Vector(loc)).to_track_quat("-Z", "Y").to_euler()
    # tall soft lights at the sides and over the top: they draw the edges
    light((-3.4, -1.2, 0.6), 0.7, 5, 120, "#F4FFF6")
    light((3.4, -1.0, 0.6), 0.7, 5, 120, "#F4FFF6")
    light((0, -0.6, 4.2), 5, 0.8, 110)
    light((-1.5, -6, 2.5), 2, 2, 40)


def shown(shot, g, w, h, r, y, dim):
    p = screen(shot)
    SHOTS.append((p, g, [(x * w / 2, y, z * h / 2) for x, z in ((-1, 1), (1, 1), (1, -1), (-1, -1))], r / w, dim))
    return p


def lay(name):
    """Lays the app's own pictures into the holes, the furthest first: each
    is warped at three times the size and brought down once."""
    sc, over = bpy.context.scene, 3
    p = os.path.join(OUT, name + ".png")
    top = Image.open(p).convert("RGBA")
    W, H = top.size
    under = Image.new("RGBA", (W, H))
    bpy.context.view_layer.update()
    far = lambda s: -(s[1].matrix_world.translation - sc.camera.location).length
    for path, g, corners, radius, dim in sorted(SHOTS, key=far):
        to = []
        for co in corners:
            q = world_to_camera_view(sc, sc.camera, g.matrix_world @ Vector(co))
            to.append((q.x * W, (1 - q.y) * H))
        x0, y0 = max(0, int(min(x for x, _ in to)) - 2), max(0, int(min(y for _, y in to)) - 2)
        x1, y1 = min(W, int(max(x for x, _ in to)) + 3), min(H, int(max(y for _, y in to)) + 3)
        im = Image.open(path).convert("RGB")
        if dim < 1:
            im = ImageEnhance.Brightness(im).enhance(dim ** (1 / 2.2))
        w, h = im.size
        cut = Image.new("L", (w, h))
        ImageDraw.Draw(cut).rounded_rectangle((0, 0, w - 1, h - 1), radius * w * 0.97, fill=255)
        im.putalpha(cut)
        # the eight numbers that take a point here to its pixel in the screen
        rows, want = [], []
        for (x, y), (u, v) in zip(to, ((0, 0), (w, 0), (w, h), (0, h))):
            x, y = (x - x0) * over, (y - y0) * over
            rows += [[x, y, 1, 0, 0, 0, -u * x, -u * y], [0, 0, 0, x, y, 1, -v * x, -v * y]]
            want += [u, v]
        k = np.linalg.solve(np.array(rows), np.array(want))
        big = im.transform(((x1 - x0) * over, (y1 - y0) * over), Image.PERSPECTIVE, k, Image.BICUBIC)
        under.alpha_composite(big.resize((x1 - x0, y1 - y0), Image.LANCZOS), (x0, y0))
    under.alpha_composite(top)
    under.save(p)


def mark(name, co):
    sc = bpy.context.scene
    bpy.context.view_layer.update()
    p = world_to_camera_view(sc, sc.camera, Vector(co))
    return MARKS.setdefault(name, []).append([round(p.x, 4), round(1 - p.y, 4)])


def shoot(name):
    p = os.path.join(OUT, name + ".png")
    bpy.context.scene.render.filepath = p
    bpy.ops.render.render(write_still=True)
    lay(name)
    if name in MARKS:
        with open(os.path.join(OUT, name + ".json"), "w") as f:
            json.dump(MARKS[name], f)
    print("drawn", name, flush=True)


# --- the pictures ------------------------------------------------------------

def fan(z=-0.62, x=0.0, s=1.0, wide=1.0):
    """The phones of the website's opening: one in front, the rest turned away."""
    phone("today-light", (x, -0.35, z), (-3, 0, 0), 0.86 * s)
    for side, shot, far in ((-1, "money-light", "orders-light"), (1, "shop-light", "school-light")):
        phone(shot, (x + side * 0.66 * wide * s, 0.35, z + 0.05), (-3, side * 1, -side * 20), 0.8 * s, 0.86)
        phone(far, (x + side * 1.12 * wide * s, 1.1, z + 0.12), (-3, side * 2, -side * 32), 0.78 * s, 0.66)


def s1():  # the opening
    room(1080, 1920)
    fan(-0.52, 0, 1.04, 0.86)


def s2():  # an order, taken and carried
    room(1080, 1920)
    phone("delivery-rider-light", (0.5, 0.75, -0.32), (2, 3, -26), 0.86, 0.7)
    phone("orders-light", (-0.13, -0.2, -0.48), (2, 2, -17), 1.0)


def s3():  # money
    room(1080, 1920)
    phone("money-light", (0.02, 0, -0.5), (2, -2, 18), 1.02)


def s4():  # asked out loud
    room(1080, 1920)
    phone("voice-answer-light", (0, 0, -0.5), (2, 2, -14), 0.98)


def s5():  # one sale, along the line of light
    room(1080, 1920, up=0.75)
    floor, sc = -1.2, 0.82
    bpy.ops.mesh.primitive_plane_add(size=60, location=(0, 0, floor))
    # a dark mirror that goes away into the dark
    m = bpy.data.materials.new("floor")
    m.use_nodes = True
    n, l = m.node_tree.nodes, m.node_tree.links
    n.clear()
    geo, xyz, far = n.new("ShaderNodeNewGeometry"), n.new("ShaderNodeSeparateXYZ"), n.new("ShaderNodeMapRange")
    for i, v in ((1, 0.5), (2, 7.0), (3, 0.0), (4, 1.0)):
        far.inputs[i].default_value = v
    gloss, clear, mix, end = n.new("ShaderNodeBsdfGlossy"), n.new("ShaderNodeBsdfTransparent"), n.new("ShaderNodeMixShader"), n.new("ShaderNodeOutputMaterial")
    gloss.inputs["Color"].default_value = (0.07, 0.15, 0.11, 1)
    gloss.inputs["Roughness"].default_value = 0.13
    l.new(geo.outputs["Position"], xyz.inputs[0])
    l.new(xyz.outputs[1], far.inputs[0])
    l.new(far.outputs[0], mix.inputs[0])
    l.new(gloss.outputs[0], mix.inputs[1])
    l.new(clear.outputs[0], mix.inputs[2])
    l.new(mix.outputs[0], end.inputs[0])
    bpy.context.object.data.materials.append(m)
    at = lambda d: (0.2 - 0.6 * d + 0.035 * d * d, 1.55 * d)
    h = sc * 2532 / 1170 / 2 + 0.05
    for i, (shot, dim) in enumerate((("stock-sale-light", 1), ("stock-light", 0.62), ("delivery-rider-light", 0.4), ("money-light", 0.26))):
        x, y = at(i)
        sheet(shot, (x, y, floor + h), (0, 0, -15 + i * 6), sc, dim)
    glowing([(*at(-0.75 + i * 0.05), floor + 0.006) for i in range(15, 86)], 0.006, 2.2)
    x, y = at(0)
    mark("5", (x, y, floor + 0.006))
    mark("5", (*at(1), floor))


def s6():  # nothing moves without you
    room(1080, 1920)
    phone("approve-sheet-light", (0, 0, -0.5), (2, 0, 0), 0.92)


def s7():  # pay day
    room(1080, 1920)
    phone("payslip-light", (-0.5, 0.75, -0.32), (2, -3, 26), 0.86, 0.7)
    phone("payroll-run-light", (0.13, -0.2, -0.48), (2, -2, 17), 1.0)


def s8():  # schools
    room(1080, 1920)
    phone("school-light", (0.0, 0, -0.5), (2, 2, -18), 1.02)


def feature():
    room(1024, 500, view=2.1)
    fan(-0.38, 1.0, 1.0, 0.84)


scenes = {"1": s1, "2": s2, "3": s3, "4": s4, "5": s5, "6": s6, "7": s7, "8": s8, "feature": feature}
for n, f in scenes.items():
    if not ONLY or n in ONLY:
        f()
        shoot(n)
