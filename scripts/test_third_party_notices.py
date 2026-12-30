#!/usr/bin/env python3
import unittest

import check_third_party_notices as notices


class ThirdPartyNoticeTests(unittest.TestCase):
    def test_notices_exist_and_packaging_includes_them(self):
        notices.check_index()
        notices.check_packaging_sources()
        notices.check_archive_layout()

    def test_protocol_snapshot_is_not_treated_as_notices(self):
        text = notices.NOTICE.read_text(encoding="utf-8")
        self.assertIn("third_party/eos-core-protocol", text)
        self.assertNotIn("schema.json", notices.INSTALLER.read_text(encoding="utf-8"))


if __name__ == "__main__":
    unittest.main()
