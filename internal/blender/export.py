"""Runs after the model: writes what the camera sees as projected triangles.
Nothing is rendered by Blender, so it is light on the machine."""
import json
import os

import bpy
import numpy as np
from mathutils import Vector

VIEWS = {
    "front": (0, -1, 0), "back": (0, 1, 0), "left": (-1, 0, 0), "right": (1, 0, 0),
    "top": (0, -0.001, 1), "three-quarter": (0.7, -1, 0.35), "iso": (1, -1, 0.8165),
}
KINDS = {"MESH", "CURVE", "SURFACE", "META", "FONT"}


def to_hex(rgb):
    out = "#"
    for v in rgb[:3]:
        v = min(max(v, 0), 1)
        v = v * 12.92 if v <= 0.0031308 else 1.055 * v ** (1 / 2.4) - 0.055
        out += "%02X" % round(v * 255)
    return out


def color_of(mat):
    if mat is None:
        return "#BFBFBF"
    if "svgm" in mat:
        return to_hex(mat.diffuse_color)
    if mat.node_tree:
        for node in mat.node_tree.nodes:
            if node.type == "BSDF_PRINCIPLED" and not node.inputs["Base Color"].is_linked:
                return to_hex(node.inputs["Base Color"].default_value)
    return to_hex(mat.diffuse_color)


def collect(graph):
    """Every visible object as (name, color, corners, normals), in the world."""
    out = []
    for inst in graph.object_instances:
        obj = inst.object
        if obj.type not in KINDS or not inst.show_self or obj.original.hide_render:
            continue
        data = obj.to_mesh()
        if data is None:
            continue
        data.calc_loop_triangles()
        count = len(data.loop_triangles)
        if count:
            loops, mats = np.empty(count * 3, np.int32), np.empty(count, np.int32)
            data.loop_triangles.foreach_get("loops", loops)
            data.loop_triangles.foreach_get("material_index", mats)
            verts = np.empty(len(data.loops), np.int32)
            data.loops.foreach_get("vertex_index", verts)
            co = np.empty(len(data.vertices) * 3, np.float64)
            data.vertices.foreach_get("co", co)
            normals = np.empty(len(data.loops) * 3, np.float64)
            data.corner_normals.foreach_get("vector", normals)
            world = np.array(inst.matrix_world)
            co = co.reshape(-1, 3) @ world[:3, :3].T + world[:3, 3]
            normals = normals.reshape(-1, 3) @ np.linalg.pinv(world[:3, :3])
            for m in np.unique(mats):
                pick = loops.reshape(-1, 3)[mats == m].ravel()
                slot = obj.material_slots[m].material if m < len(obj.material_slots) else None
                name = obj.name if len(np.unique(mats)) == 1 else "%s-%d" % (obj.name, m)
                out.append((name, color_of(slot), co[verts[pick]], normals[pick]))
        obj.to_mesh_clear()
    return out


def frame(parts, view, ratio):
    """A flat camera from the given side, with everything in 84% of the canvas."""
    cam = bpy.data.objects.new("svgm-camera", bpy.data.cameras.new("svgm-camera"))
    bpy.context.collection.objects.link(cam)
    cam.data.type = "ORTHO"
    turn = Vector(VIEWS[view]).to_track_quat("Z", "Y").to_matrix()
    pts = np.concatenate([p[2] for p in parts]) @ np.array(turn)
    low, high = pts.min(0), pts.max(0)
    size = high - low
    middle = (low + high) / 2
    reach = float(np.linalg.norm(size)) + 1
    middle[2] = high[2] + reach
    cam.matrix_world = turn.to_4x4()
    cam.matrix_world.translation = turn @ Vector(middle)
    need = max(size[0] / min(ratio, 1), size[1] * max(ratio, 1)) if ratio >= 1 else max(size[0] / ratio, size[1])
    cam.data.ortho_scale = max(float(need), 1e-6) / 0.84
    cam.data.clip_start, cam.data.clip_end = 0.01, reach * 4
    return cam


def main():
    width, height = (float(v) for v in os.environ["SVGM_SIZE"].split("x"))
    view = os.environ.get("SVGM_VIEW", "")
    bpy.context.view_layer.update()
    parts = collect(bpy.context.evaluated_depsgraph_get())
    if not parts:
        raise SystemExit("svgm: the scene has no visible object")
    cam = bpy.context.scene.camera
    if view or cam is None:
        cam = frame(parts, view or "three-quarter", width / height)
    bpy.context.view_layer.update()
    graph = bpy.context.evaluated_depsgraph_get()
    look = np.array(cam.matrix_world.normalized().inverted())
    lens = np.array(cam.calc_matrix_camera(graph, x=int(width), y=int(height)))
    objects = []
    for name, color, co, normals in parts:
        flat = np.c_[co, np.ones(len(co))] @ (lens @ look).T
        ahead = (flat[:, 3].reshape(-1, 3) > 1e-6).all(1).repeat(3)  # not behind the camera
        flat = flat[ahead]
        if not len(flat):
            continue
        flat = flat[:, :3] / flat[:, 3:]
        flat[:, 0] = (flat[:, 0] + 1) / 2 * width
        flat[:, 1] = (1 - flat[:, 1]) / 2 * height
        turned = normals[ahead] @ look[:3, :3].T
        objects.append({"name": name, "color": color,
                        "p": np.clip(flat, -1e6, 1e6).round(5).ravel().tolist(),
                        "n": turned.round(4).ravel().tolist()})
    with open(os.environ["SVGM_OUT"], "w") as f:
        json.dump({"width": width, "height": height, "objects": objects}, f)


main()
