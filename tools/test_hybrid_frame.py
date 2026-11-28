import unittest
from hybrid_frame import frame_contact_ids

CASES = [
 ([(7,3,[1,2]),(7,0,[3])], [1,2,3]),
 ([(7,3,[1]),(7,0,[2]),(7,0,[3])], [1,2,3]),
 ([(7,3,[3,1,2])], [3,1,2]),
 ([(7,0,[])], []),
 ([], None),
 ([(7,3,[1,2]),(8,0,[3])], None),
 ([(7,3,[1,2]),(7,1,[3])], None),
 ([(7,3,[1,2]),(7,0,[2])], None),
 ([(7,3,[1,2])], None),
 ([(7,3,[1,2,3]),(7,0,[4])], None),
 ([(7,3,[1,2,3]),(7,0,[])], None),
 ([(7,3,[]),(7,0,[1,2,3])], None),
 ([(7,0,[]),(7,0,[])], None),
 ([(7,6,[1,2,3,4,5,6])], None),
]
class Frame(unittest.TestCase):
    def test_frozen_acceptance(self):
        for reports,want in CASES:
            with self.subTest(reports=reports):self.assertEqual(frame_contact_ids(reports),want)
        print('Frozen hybrid fixture equivalents: 14/14')
    def test_partition_property(self):
        n=0
        # Every contiguous partition of 1..5 unique IDs must round-trip in order.
        for total in range(1,6):
            ids=list(range(total,0,-1))
            for mask in range(1 << (total-1)):
                parts=[[]]
                for i,x in enumerate(ids):
                    if i and mask & (1<<(i-1)):parts.append([])
                    parts[-1].append(x)
                reports=[(31,total if i==0 else 0,p) for i,p in enumerate(parts)]
                self.assertEqual(frame_contact_ids(reports),ids);n+=1
                if len(parts)>1:
                    bad=reports.copy();scan,count,contacts=bad[-1];bad[-1]=(scan+1,count,contacts)
                    self.assertIsNone(frame_contact_ids(bad));n+=1
                    bad=reports.copy();bad[-1]=(scan,count,[ids[0]]+contacts[1:])
                    self.assertIsNone(frame_contact_ids(bad));n+=1
        print(f'Independent partition/mutation checks: {n}/{n}')
if __name__=='__main__':unittest.main(verbosity=2)
