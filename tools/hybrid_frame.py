"""Normalized PTP packet fixture oracle; NOT used by the live HID decoder.
Input is a type-validated list of (scan_time, total_count, list_of_contact_ids).
This handles one complete frame, not a stream or raw HID bytes.
"""
def frame_contact_ids(reports):
    if not reports:
        return None
    scan, total, first = reports[0]
    if not 0 <= total <= 5:
        return None
    if total == 0:
        return [] if len(reports) == 1 and not first else None
    result = []
    seen = set()
    for index, (stamp, count, ids) in enumerate(reports):
        if stamp != scan or (index != 0 and count != 0) or not ids:
            return None
        for ident in ids:
            if ident in seen or len(result) >= total:
                return None
            seen.add(ident)
            result.append(ident)
    return result if len(result) == total else None
