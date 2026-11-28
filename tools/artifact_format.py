def artifact_format(data):
    if not isinstance(data, bytes) or len(data) < 64:
        return None
    if data[:2] == b'MZ':
        p = int.from_bytes(data[60:64], 'little')
        if p >= 64 and len(data) >= p + 26 and data[p:p+4] == b'PE\x00\x00' and data[p+4:p+6] == b'\x64\x86' and data[p+24:p+26] == b'\x0b\x02':
            return 'windows-x64'
    if data.startswith(b'\x7f\x45\x4c\x46\x02\x01') and data[18:20] == b'\x3e\x00':
        return 'linux-x64'
    return None
