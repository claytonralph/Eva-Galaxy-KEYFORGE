"""Frozen desktop entry point. Explicit self-test uses disposable local files only."""
import sys
from nexus.app import main

if __name__ == '__main__':
    if sys.argv[1:] == ['--self-test']:
        import unittest
        from scripts.nexus_gui_test import GUI
        result = unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.loadTestsFromTestCase(GUI))
        raise SystemExit(0 if result.wasSuccessful() else 1)
    if len(sys.argv) != 1:
        raise SystemExit('Unknown argument')
    raise SystemExit(main())
