"""Helpers for modelling with few lines. Z is up, the front faces -Y.

Import them in a model script with: from svgm_model import *
"""
import math

import bpy
from mathutils import Matrix, Vector


def clear():
    """Empty the scene, the default cube, light and camera included."""
    for obj in list(bpy.data.objects):
        bpy.data.objects.remove(obj, do_unlink=True)


def _linear(v):
    return v / 12.92 if v <= 0.04045 else ((v + 0.055) / 1.055) ** 2.4


def material(color):
    """The material of a color like '#E8743B', made once."""
    found = bpy.data.materials.get(color)
    if found:
        return found
    h = color.lstrip("#")
    rgb = [_linear(int(h[i:i + 2], 16) / 255) for i in (0, 2, 4)]
    mat = bpy.data.materials.new(color)
    mat.diffuse_color = (*rgb, 1)
    mat["svgm"] = color
    return mat


def _finish(obj, name, color, smooth, mirror):
    obj.name = name
    obj.data.materials.clear()
    obj.data.materials.append(material(color))
    for poly in obj.data.polygons:
        poly.use_smooth = smooth
    if mirror:
        bpy.context.view_layer.update()
        obj.data.transform(obj.matrix_world)
        obj.matrix_world.identity()
        mod = obj.modifiers.new("mirror", "MIRROR")
        mod.use_axis = (True, False, False)
    return obj


def ball(name, at, size, color, turn=(0, 0, 0), mirror=False):
    """An ellipsoid: center, full size (x, y, z), turn in degrees.
    mirror=True also makes it on the other side of x = 0."""
    bpy.ops.mesh.primitive_uv_sphere_add(segments=64, ring_count=32, radius=0.5, location=at,
                                         rotation=[math.radians(t) for t in turn])
    obj = bpy.context.object
    obj.scale = size
    return _finish(obj, name, color, True, mirror)


def box(name, at, size, color, round=0.0, turn=(0, 0, 0), mirror=False):
    """A box; round is the radius of its edges."""
    bpy.ops.mesh.primitive_cube_add(size=1, location=at, rotation=[math.radians(t) for t in turn])
    obj = bpy.context.object
    obj.data.transform(Matrix.Diagonal((*size, 1)))
    if round > 0:
        mod = obj.modifiers.new("round", "BEVEL")
        mod.width = min(round, min(size) / 2 * 0.99)
        mod.segments = 8
    return _finish(obj, name, color, False, mirror)


def tube(name, points, color, mirror=False, flat=1.0):
    """A round tapering body through points (x, y, z, radius): limbs, tails,
    necks, trunks, and cones or cylinders with 2 points. flat squeezes it
    along y."""
    curve = []
    count = len(points)
    for i in range(count - 1):
        p = [Vector(points[max(i - 1, 0)]), Vector(points[i]), Vector(points[i + 1]), Vector(points[min(i + 2, count - 1)])]
        for k in range(12):
            t = k / 12
            curve.append(0.5 * (2 * p[1] + (p[2] - p[0]) * t + (2 * p[0] - 5 * p[1] + 4 * p[2] - p[3]) * t * t
                                + (3 * p[1] - p[0] - 3 * p[2] + p[3]) * t ** 3))
    curve.append(Vector(points[-1]))
    spots = [Vector(c[:3]) for c in curve]
    radii = [max(c[3], 0.0) for c in curve]
    start, end = (spots[1] - spots[0]).normalized(), (spots[-1] - spots[-2]).normalized()
    rings = []
    for a in range(8):  # the round ends
        s, c = math.sin(math.pi / 2 * a / 8), math.cos(math.pi / 2 * a / 8)
        rings.append((spots[0] - start * radii[0] * c, radii[0] * s, start))
    for i, spot in enumerate(spots):
        rings.append((spot, radii[i], (spots[min(i + 1, len(spots) - 1)] - spots[max(i - 1, 0)]).normalized()))
    for a in range(7, -1, -1):
        s, c = math.sin(math.pi / 2 * a / 8), math.cos(math.pi / 2 * a / 8)
        rings.append((spots[-1] + end * radii[-1] * c, radii[-1] * s, end))
    sides = 32
    verts, faces = [], []
    across = start.orthogonal().normalized()
    for spot, radius, ahead in rings:
        across = (across - ahead * across.dot(ahead)).normalized()
        other = ahead.cross(across)
        for k in range(sides):
            a = 2 * math.pi * k / sides
            off = (across * math.cos(a) + other * math.sin(a)) * radius
            verts.append((spot.x + off.x, spot.y + off.y * flat, spot.z + off.z))
    for r in range(len(rings) - 1):
        for k in range(sides):
            n = (k + 1) % sides
            faces.append((r * sides + k, r * sides + n, (r + 1) * sides + n, (r + 1) * sides + k))
    data = bpy.data.meshes.new(name)
    data.from_pydata(verts, [], faces)
    obj = bpy.data.objects.new(name, data)
    bpy.context.collection.objects.link(obj)
    return _finish(obj, name, color, True, mirror)


def turned(name, profile, color, at=(0, 0, 0)):
    """A turned shape, as on a lathe, about the vertical axis: profile is a
    list of (radius, height) from bottom to top. Vases, cups, bottles."""
    sides = 96
    verts, faces = [], []
    for radius, height in profile:
        for k in range(sides):
            a = 2 * math.pi * k / sides
            verts.append((at[0] + radius * math.cos(a), at[1] + radius * math.sin(a), at[2] + height))
    for r in range(len(profile) - 1):
        for k in range(sides):
            n = (k + 1) % sides
            faces.append((r * sides + k, r * sides + n, (r + 1) * sides + n, (r + 1) * sides + k))
    data = bpy.data.meshes.new(name)
    data.from_pydata(verts, [], faces)
    obj = bpy.data.objects.new(name, data)
    bpy.context.collection.objects.link(obj)
    return _finish(obj, name, color, True, False)
