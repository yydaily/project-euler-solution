class Solver {
    static final long mod = 398874989, root = 326226736;
    static final int width = 20000;

    static class Powers {
        long[] lo = new long[width], hi = new long[width];

        Powers(long base) {
            lo[0] = hi[0] = 1;
            for (int i = 1; i < width; ++i) lo[i] = lo[i-1] * base % mod;
            long step = lo[width-1] * base % mod;
            for (int i = 1; i < width; ++i) hi[i] = hi[i-1] * step % mod;
        }

        long get(int e) {
            return hi[e / width] * lo[e % width] % mod;
        }
    }

    static long fifth(long x) {
        long y = x*x % mod;
        return y*y % mod * x % mod;
    }

    static long solve(int m) {
        Powers pos = new Powers(root + 2), neg = new Powers(root - 2);
        long prev = 5, e = 5, total = 0;
        for (int i = 2; i <= m; ++i) {
            long x = pos.get((int)e), y = neg.get((int)e);
            // 271947667 is the inverse of twice the chosen square root.
            long p = (x + y) * 271947667 % mod;
            long q = (x - y + mod) * ((mod + 1) / 2) % mod;
            total += fifth(p) + fifth(q);
            long next = prev * e % (mod - 1);
            prev = e;
            e = next;
        }
        return total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1618034));
    }
}
