import unittest
from release_gate import version_ok
class GateTests(unittest.TestCase):
    def test_versions(self):
        for s in ['go1.23.2','go1.27.4','go1.28rc1','devel','go1.27.5 evil','go1.27']:
            self.assertFalse(version_ok(s), s)
        for s in ['go1.27.5','go1.27.6','go1.28.1']:
            self.assertTrue(version_ok(s),s)
if __name__=='__main__': unittest.main()
