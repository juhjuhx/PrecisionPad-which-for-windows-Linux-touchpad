#!/usr/bin/env python3
"""Isolated fake home and service manager. No real KWin/systemctl invocation."""
import hashlib, os, subprocess, tempfile, unittest
from pathlib import Path
SCRIPT=Path(__file__).resolve().parents[1]/'native/install-linux-drag.sh'
class Uninstall(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(); self.root=Path(self.tmp.name); self.home=self.root/'home'; self.home.mkdir(); self.bin=self.root/'bin'; self.bin.mkdir()
        for name,script in [('id','#!/bin/sh\n[ "$1" = -u ] && echo 1000\n'),('systemctl','#!/bin/sh\n[ "$1 $2" = "--user daemon-reload" ] || exit 99\nprintf "reload\\n" >> "$TEST_LOG"\nexit "${TEST_RELOAD_EXIT:-0}"\n')]:
            f=self.bin/name;f.write_text(script);f.chmod(0o755)
        self.lib=self.home/'.local/lib/precisionpad/libprecisionpad-drag.so'; self.marker=Path(str(self.lib)+'.sha256');self.drop=self.home/'.config/systemd/user/plasma-kwin_wayland.service.d/95-precisionpad-drag.conf'; self.log=self.root/'service.log'
        self.env=dict(os.environ,HOME=str(self.home),XDG_CONFIG_HOME=str(self.home/'.config'),PATH=str(self.bin)+':'+os.environ['PATH'],TEST_LOG=str(self.log))
    def tearDown(self): self.tmp.cleanup()
    def install_fixture(self, marker=True):
        self.lib.parent.mkdir(parents=True);self.drop.parent.mkdir(parents=True);self.lib.write_bytes(b'fixture helper');self.drop.write_text('[Service]\nEnvironment="LD_PRELOAD='+str(self.lib)+'"\n');
        if marker:self.marker.write_text(hashlib.sha256(self.lib.read_bytes()).hexdigest()+'\n')
    def run_cmd(self,ok=True,**env):
        r=subprocess.run(['bash',str(SCRIPT),'--uninstall'],env=dict(self.env,**env),capture_output=True,text=True);self.assertEqual(r.returncode==0,ok,(r.stdout,r.stderr));return r
    def test_absent(self):self.run_cmd();self.assertFalse(self.log.exists())
    def test_valid(self):self.install_fixture();self.run_cmd();self.assertFalse(any(p.exists() for p in (self.lib,self.drop,self.marker)));self.assertEqual(self.log.read_text(),'reload\n');self.run_cmd()
    def test_legacy(self):self.install_fixture(False);self.run_cmd(False);self.assertTrue(self.lib.exists() and self.drop.exists());self.assertFalse(self.log.exists())
    def test_modified(self):self.install_fixture();self.lib.write_bytes(b'replacement');self.run_cmd(False);self.assertEqual(self.lib.read_bytes(),b'replacement');self.assertTrue(self.drop.exists())
    def test_drop_changed(self):self.install_fixture();self.drop.write_text('other');self.run_cmd(False);self.assertEqual(self.drop.read_text(),'other');self.assertTrue(self.lib.exists())
    def test_missing_drop(self):self.install_fixture();self.drop.unlink();self.run_cmd(False);self.assertTrue(self.lib.exists())
    def test_symlink(self):self.install_fixture();outside=self.root/'other.so';outside.write_bytes(b'fixture helper');self.lib.unlink();self.lib.symlink_to(outside);self.run_cmd(False);self.assertTrue(self.lib.is_symlink() and outside.exists())
    def test_reload_failure(self):self.install_fixture();self.run_cmd(False,TEST_RELOAD_EXIT='1');self.assertTrue(all(p.exists() for p in (self.drop,self.lib,self.marker)));self.assertIn('LD_PRELOAD',self.drop.read_text())
if __name__=='__main__': unittest.main(verbosity=2)
