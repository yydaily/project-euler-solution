class Solver {
    static long ceilRoot(long x) {
        long s = (long) Math.sqrt((double) x);
        return s * s < x ? s + 1 : s;
    }

    static long signAt(long i, long inner, long outer) {
        long width = ceilRoot(outer - i*i) - ceilRoot(inner - i*i);
        return 1 - 2 * (width & 1);
    }

    static long turns(long n) {
        if (n == 5) return 3;  // (3,3), (3,4), (4,3)
        long inner = (n - 1) * (n - 1), outer = n * n;
        if (n % 2 != 0) {
            // Row zero has odd weight. An even row certifies impossibility.
            for (long i = 1; i < n; ++i) {
                if (signAt(i, inner, outer) == 1) return 0;
            }
            throw new IllegalArgumentException("No parity obstruction");
        }

        long h = ceilRoot(inner / 2 + 1);
        long cells = 0, odd = 0, correction = 0;
        long prevLeft = h, prevSign = 0;
        for (long i = h; i < n; ++i) {
            long left = ceilRoot(inner - i*i);
            long right = ceilRoot(outer - i*i);
            long width = Math.min(h, right) - left;
            long parity = (right - left) & 1;
            long sign = 1 - 2 * parity;
            // Each overlap identifies one low column of degree two.
            long overlap = Math.min(h, right) - prevLeft;
            correction += 2 * overlap * (prevSign + sign) - sign * width;
            cells += width;
            odd += parity;
            prevLeft = left;
            prevSign = sign;
        }
        odd += 2 * h - cells;

        long corner = 0;
        for (long i = h; i*i + h*h < outer; ++i) {
            for (long j = h; i*i + j*j < outer; ++j) {
                corner += signAt(i, inner, outer) * signAt(j, inner, outer);
            }
        }
        return 2 * odd * (n - odd) + 2 * correction + corner;
    }

    static long solve() {
        long total = 0;
        for (int i = 3; i <= 31; ++i) total += turns((1L << i) - i);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
