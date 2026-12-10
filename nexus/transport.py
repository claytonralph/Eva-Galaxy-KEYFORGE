"""Bounded direct-child capture for the trusted, fixed local KEYFORGE engine.

Not a sandbox. Descendants holding inherited pipes are outside the trust model.
Reader threads are daemonised and cleanup waits are bounded even in that case.
"""
import subprocess
import threading
import time

MAX_STDOUT = 262144

class TransportError(RuntimeError):
    pass

def capture(argv, *, cwd, timeout=15):
    deadline = time.monotonic() + timeout
    with_error = threading.Event()
    output = bytearray()
    p = subprocess.Popen(argv, cwd=cwd, stdin=subprocess.DEVNULL,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                         bufsize=0, shell=False,
                         creationflags=getattr(subprocess, 'CREATE_NO_WINDOW', 0))
    def drain(pipe, limit, destination):
        try:
            while True:
                chunk = pipe.read(min(4096, limit - len(destination) + 1))
                if not chunk:
                    return
                if len(chunk) > limit - len(destination):
                    with_error.set()
                    return
                destination.extend(chunk)
        except (OSError, ValueError):
            with_error.set()
        finally:
            pipe.close()
    # Any stderr byte is an error. Do not retain it.
    workers = [threading.Thread(target=drain, args=(p.stdout, MAX_STDOUT, output), daemon=True),
               threading.Thread(target=drain, args=(p.stderr, 0, bytearray()), daemon=True)]
    try:
        for t in workers:
            t.start()
        while p.poll() is None or any(t.is_alive() for t in workers):
            left = deadline - time.monotonic()
            if left <= 0 or with_error.wait(min(0.01, left)):
                raise TransportError('Engine output rejected or deadline exceeded.')
        if with_error.is_set() or p.returncode != 0:
            raise TransportError('Engine rejected or failed.')
        return bytes(output)
    finally:
        if p.poll() is None:
            try:
                p.kill()
            except OSError:
                pass
        try:
            p.wait(timeout=0.25)
        except subprocess.TimeoutExpired:
            pass
        for t, pipe in zip(workers, (p.stdout, p.stderr)):
            if t.ident is None:
                pipe.close()
            else:
                t.join(timeout=0.1)
