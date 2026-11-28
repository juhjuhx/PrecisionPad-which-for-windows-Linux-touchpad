#!/usr/bin/env python3
"""Frozen acceptance equivalents and independent actual artifact checks."""
import hashlib, unittest
from pathlib import Path
from artifact_format import artifact_format

def elf():
    e=bytearray(64); e[:6]=b'\x7fELF\x02\x01'; e[18:20]=b'\x3e\x00'; return e

def pe(offset=64):
    p=bytearray(offset+26); p[:2]=b'MZ'; p[60:64]=offset.to_bytes(4,'little'); p[offset:offset+6]=b'PE\x00\x00\x64\x86'; p[offset+24:offset+26]=b'\x0b\x02'; return p

def original_cases():
    e=elf(); p=pe(); cases=[(bytes(e),'linux-x64'),(bytes(e[:20]),None)]
    for idx,val in [(4,1),(5,2),(18,0xb7)]:
        x=e.copy();x[idx]=val;cases.append((bytes(x),None))
    cases.extend([(bytes(p),'windows-x64'),(bytes(p[:89]),None)])
    x=p.copy();x[88:90]=b'\x0b\x01';cases.append((bytes(x),None))
    x=p.copy();x[68:70]=b'\x4c\x01';cases.append((bytes(x),None))
    x=p.copy();x[60:64]=b'\xff'*4;cases.append((bytes(x),None))
    cases.extend([(b'',None),(None,None),('MZ',None),(bytearray(64),None)])
    return cases

class Gate(unittest.TestCase):
    def test_original(self):
        cases=original_cases(); self.assertEqual(len(cases),14)
        for i,(data,expected) in enumerate(cases):
            with self.subTest(case=i): self.assertEqual(artifact_format(data),expected)
        print('original acceptance equivalents: 14/14')
    def test_regression_red(self):
        # Execute only exact, locally inspected historical fixture in restricted namespace.
        p=Path(__file__).resolve().parent/'fixtures/artifact_format_nested_elf.py.txt'
        raw=p.read_bytes(); self.assertEqual(hashlib.sha256(raw).hexdigest(),'164e88f45b0e0ef6e767824116aa8967517f671c4aead6d1e58059451bff3477')
        ns={'__builtins__':{'isinstance':isinstance,'bytes':bytes,'len':len,'int':int}}; exec(compile(raw,'reviewed_seed','exec'),ns)
        self.assertIsNone(ns['artifact_format'](bytes(elf())))
        self.assertEqual(ns['artifact_format'](bytes(pe())),'windows-x64')
    def test_mutations(self):
        n=0
        for offset in (64,65,128,512):
            p=pe(offset); self.assertEqual(artifact_format(bytes(p)),'windows-x64');n+=1
            for i in [0,1,offset,offset+1,offset+2,offset+3,offset+4,offset+5,offset+24,offset+25]:
                x=p.copy();x[i]^=1;self.assertIsNone(artifact_format(bytes(x)),(offset,i));n+=1
            self.assertIsNone(artifact_format(bytes(p[:-1])));n+=1
        for i in (0,1,2,3,4,5,18,19):
            x=elf();x[i]^=1;self.assertIsNone(artifact_format(bytes(x)),i);n+=1
        print(f'independent mutation/boundary: {n}/{n}')
    def test_real_artifacts(self):
        root=Path(__file__).resolve().parents[1]/'artifacts/rebuild'
        for name,expected in [('PrecisionPad-linux-x86_64','linux-x64'),('PrecisionPad-windows-x64.exe','windows-x64')]:
            p=root/name;self.assertEqual(artifact_format(p.read_bytes()),expected)
            print(f'{name} header gate {expected} SHA256={hashlib.sha256(p.read_bytes()).hexdigest()}')

if __name__=='__main__': unittest.main(verbosity=2)
