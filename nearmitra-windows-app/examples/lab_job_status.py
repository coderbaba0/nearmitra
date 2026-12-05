"""Write sample lab status data only. NearMitra remains the reader/evaluator.
No process launch, network, adapter control or third-party Python dependencies.
"""
import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
import tempfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', required=True, type=Path)
    parser.add_argument('--job-id', default='lab-job-001')
    parser.add_argument('--status', required=True,
                        choices=['queued', 'running', 'completed', 'failed', 'cancelled'])
    args = parser.parse_args()
    if not re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9._-]{0,63}', args.job_id):
        parser.error('job-id must be 1-64 ASCII letters/digits/dot/underscore/hyphen')
    document = {'schema_version': 1, 'job_id': args.job_id, 'status': args.status,
                'source_timestamp': datetime.now(timezone.utc).isoformat()}
    # Atomic replacement avoids presenting half-written JSON to explicit readers.
    args.output.parent.mkdir(parents=True, exist_ok=True)
    temporary = None
    try:
        with tempfile.NamedTemporaryFile(mode='w', encoding='utf-8',
                                         dir=args.output.parent, delete=False) as handle:
            temporary = Path(handle.name)
            json.dump(document, handle, indent=2)
            handle.write('\n')
            handle.flush()
            os.fsync(handle.fileno())
        os.replace(temporary, args.output)
    finally:
        if temporary is not None:
            temporary.unlink(missing_ok=True)
    print(json.dumps(document))


if __name__ == '__main__':
    main()
