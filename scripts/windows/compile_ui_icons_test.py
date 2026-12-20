"""Security boundaries for the offline Windows vector compiler."""
from pathlib import Path
import runpy,unittest

compile_svg=runpy.run_path(str(Path(__file__).with_name('compile-ui-icons.py')))['compile_svg']

class StaticSvgTests(unittest.TestCase):
    def test_passive_geometry_inherits_theme_colors(self):
        icon=compile_svg(b'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#212121" d="M1 1H4V4Z"/></svg>')
        self.assertEqual(icon['tree']['children'][0]['attributes']['fill'],'currentColor')

    def test_external_executable_or_unknown_svg_content_is_rejected(self):
        cases=[b'<?xml-stylesheet href="https://example.invalid/x.css"?><svg viewBox="0 0 24 24"/>',b'<!DOCTYPE svg><svg viewBox="0 0 24 24"/>',b'<svg viewBox="0 0 24 24"><script>alert(1)</script></svg>',b'<svg viewBox="0 0 24 24" onload="alert(1)"/>',b'<svg viewBox="0 0 24 24"><foreignObject/></svg>',b'<svg viewBox="0 0 24 24"><image href="https://example.invalid/x.png"/></svg>',b'<svg viewBox="0 0 24 24"><path fill="url(https://example.invalid/x.svg)"/></svg>']
        for case in cases:
            with self.subTest(case=case[:80]),self.assertRaises(ValueError):compile_svg(case)

    def test_document_size_is_bounded(self):
        with self.assertRaises(ValueError):compile_svg(b'<svg>'+b' '*16384+b'</svg>')

    def test_shape_dimensions_survive_root_sizing_normalization(self):
        icon=compile_svg(b'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><rect x="4" y="7" width="16" height="13" rx="5"/></svg>')
        self.assertNotIn('width',icon['tree']['attributes'])
        self.assertEqual(icon['tree']['children'][0]['attributes']['width'],'16')
        self.assertEqual(icon['tree']['children'][0]['attributes']['height'],'13')

if __name__=='__main__':unittest.main()
