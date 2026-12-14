#!/usr/bin/env python3
"""AC1.2 verdict (recalibrated 2026-12-14): the grader is judged on the rows an older binary does
NOT reproduce; ``version`` rows measure the language. Hermetic: no binary, no corpus."""
import os
import sys
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import agreement  # noqa: E402

SHA = '9d9788f1b1f88be993ccac998fdc180f71268e340758cf56b42ea9a5d352ccba'
NEED = {'pipeline', 'cli_args', 'api_call_json'}


def summary(**over):
    """The 2026-12-14 run on the pinned tool: 2233 regraded, 2150 agree, 83 disagreements."""
    s = {
        'executed_tool_sha256': [SHA], 'regraded': 2233, 'agree': 2150, 'disagreements': 83,
        'disagreement_causes': {'version': 79, 'banked_stdlib_skew_v37': 2, 'banked_grade_timeout': 2},
        'per_task': {t: {} for t in NEED | {'prompt_injection'}},
    }
    s.update(over)
    return s


class Verdict(unittest.TestCase):
    def verdict(self, s, min_rows=200):
        return agreement.ac12_verdict(s, NEED, SHA, min_rows)

    def test_measured_run_passes(self):
        ok, reasons = self.verdict(summary())
        self.assertTrue(ok, reasons)
        # The old bar (raw agreement >= 0.99) would have refused this same run.
        self.assertLess(2150 / 2233, 0.99)

    def test_full_agreement_passes(self):
        ok, reasons = self.verdict(summary(agree=2233, disagreements=0, disagreement_causes={}))
        self.assertTrue(ok, reasons)

    def test_one_unexplained_refuses(self):
        ok, reasons = self.verdict(summary(disagreements=84, disagreement_causes={'version': 79, 'unexplained': 1,
                                                                                    'banked_stdlib_skew_v37': 2,
                                                                                    'banked_grade_timeout': 2}))
        self.assertFalse(ok)
        self.assertTrue(any('unexplained' in r for r in reasons), reasons)

    def test_non_version_agreement_below_bar_refuses(self):
        # 30 typed, non-version disagreements: 2150/2154 -> 2124/2154 (0.986) on the judged rows.
        ok, reasons = self.verdict(summary(agree=2124, disagreements=109,
                                           disagreement_causes={'version': 79, 'banked_grade_timeout': 30}))
        self.assertFalse(ok)
        self.assertTrue(any('excluding version-caused' in r for r in reasons), reasons)

    def test_version_drift_cannot_empty_the_sample(self):
        # 2100 of 2233 rows set aside as version-caused leaves 133 judged rows: too few to mean anything.
        ok, reasons = self.verdict(summary(agree=133, disagreements=2100, disagreement_causes={'version': 2100}))
        self.assertFalse(ok)
        self.assertTrue(any('rows remain after' in r for r in reasons), reasons)

    def test_wrong_executed_digest_refuses(self):
        ok, reasons = self.verdict(summary(executed_tool_sha256=['0' * 64]))
        self.assertFalse(ok)
        self.assertTrue(any('digest' in r for r in reasons), reasons)

    def test_required_task_missing_refuses(self):
        ok, reasons = self.verdict(summary(per_task={'pipeline': {}, 'cli_args': {}}))
        self.assertFalse(ok)
        self.assertTrue(any('api_call_json' in r for r in reasons), reasons)

    def test_too_few_rows_refuses(self):
        ok, reasons = self.verdict(summary(regraded=150, agree=150, disagreements=0, disagreement_causes={}))
        self.assertFalse(ok)
        self.assertTrue(any('fewer than 200' in r for r in reasons), reasons)


if __name__ == '__main__':
    unittest.main()
