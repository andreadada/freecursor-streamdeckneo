import json
from pathlib import Path
import tempfile
import unittest

from freecursor import Controller, load_config, parse_hotkey


class FakeDesktop:
    primary = (0, 0, 1920, 1080)
    full = (-1280, 0, 1920, 1080)

    def __init__(self):
        self.current = self.full
        self.bars = {1: True, 2: True, 3: False}

    def bounds(self):
        return self.primary, self.full

    def clip_rect(self):
        return self.current

    def clip(self, rect):
        self.current = self.full if rect is None else rect

    def taskbars(self):
        return set(self.bars)

    def visible(self, bar):
        return self.bars[bar]

    def show(self, bar, visible):
        if bar not in self.bars:
            return False
        self.bars[bar] = visible
        return True


class ControllerTests(unittest.TestCase):
    def setUp(self):
        self.desktop = FakeDesktop()
        self.now = 0
        self.app = Controller(self.desktop, 2, lambda: self.now)

    def test_toggle(self):
        self.app.cursor_toggle()
        self.assertEqual(self.desktop.current, self.desktop.primary)
        self.app.cursor_toggle()
        self.assertEqual(self.desktop.current, self.desktop.full)

    def test_hold_locks_then_releases(self):
        self.app.cursor_hold(True)
        self.app.tick(True)
        self.assertEqual(self.desktop.current, self.desktop.primary)
        self.app.tick(False)
        self.assertEqual(self.desktop.current, self.desktop.full)

    def test_hold_temporarily_unlocks(self):
        self.app.cursor_toggle()
        self.app.cursor_hold(True)
        self.assertEqual(self.desktop.current, self.desktop.full)
        self.app.tick(False)
        self.assertEqual(self.desktop.current, self.desktop.primary)

    def test_other_app_clip_is_not_overwritten(self):
        foreign = (100, 100, 500, 500)
        self.desktop.current = foreign
        self.app.cursor_toggle()
        self.assertEqual(self.desktop.current, foreign)
        self.desktop.current = self.desktop.full
        self.app.cursor_toggle()
        self.desktop.current = foreign
        self.app.tick(False)
        self.app.close()
        self.assertEqual(self.desktop.current, foreign)

    def test_display_change_releases(self):
        self.app.cursor_toggle()
        self.desktop.primary = (0, 0, 1280, 720)
        self.now = 1
        self.app.tick(False)
        self.assertEqual(self.desktop.current, self.desktop.full)

    def test_flash_extends_and_toggle_cancels(self):
        self.app.taskbar_toggle()
        self.assertEqual(self.desktop.bars, {1: False, 2: False, 3: False})
        self.app.taskbar_flash()
        self.now = 1
        self.app.taskbar_flash()
        self.now = 2
        self.app.tick(False)
        self.assertTrue(self.desktop.bars[1])
        self.now = 3
        self.app.tick(False)
        self.assertFalse(self.desktop.bars[1])
        self.app.taskbar_flash()
        self.app.taskbar_toggle()
        self.now = 10
        self.app.tick(False)
        self.assertEqual(self.desktop.bars, {1: True, 2: True, 3: False})

    def test_cleanup_and_stale_taskbar(self):
        self.app.cursor_toggle()
        self.app.taskbar_toggle()
        del self.desktop.bars[2]
        self.desktop.bars[4] = True
        self.app.close()
        self.assertEqual(self.desktop.current, self.desktop.full)
        self.assertEqual(self.desktop.bars, {1: True, 3: False, 4: True})


class ConfigTests(unittest.TestCase):
    def test_parse(self):
        self.assertEqual(parse_hotkey("Ctrl+Shift+F9"), (6, 0x78))
        for bad in ("Alt", "Alt+Alt", "Ctrl+F12", "Ctrl+Shift", "Ctrl++A", "Ctrl+Ctrl+A"):
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                parse_hotkey(bad)

    def test_default_and_duplicates(self):
        path = Path(__file__).resolve().parents[1] / "config.json"
        hotkeys, duration = load_config(path)
        self.assertEqual(len(hotkeys), 5)
        self.assertEqual(duration, 2)
        data = json.loads(path.read_text())
        data["exit"] = data["cursor_toggle"]
        with tempfile.TemporaryDirectory() as tmp:
            file = Path(tmp) / "config.json"
            file.write_text(json.dumps(data))
            with self.assertRaises(ValueError):
                load_config(file)


if __name__ == "__main__":
    unittest.main()
