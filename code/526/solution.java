class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long mul(long a, long b, long m) {
        return java.math.BigInteger.valueOf(a).multiply(java.math.BigInteger.valueOf(b)).mod(java.math.BigInteger.valueOf(m)).longValue();
    }

    static boolean prime(long n) {
        long d = n-1;
        while (d%2 == 0) d /= 2;
        // Deterministic Miller-Rabin for our large 64-bit candidates.
        for (long a : new long[]{2, 325, 9375, 28178, 450775, 9780504, 1795265022}) {
            long x = 1;
            for (long e = d; e > 0; e >>= 1) {
                if ((e&1) != 0) x = mul(x, a, n);
                a = mul(a, a, n);
            }
            if (x == 1) continue;
            for (long e = d; e < (n-1)/2 && x != n-1; e *= 2)
                x = mul(x, x, n);
            if (x != n-1) return false;
        }
        return true;
    }

    static long search(long n, int residue) {
        long start = n-(n-residue)%2520;
        int[] step = new int[9];
        for (int i = 0; i < 9; ++i) step[i] = (int)gcd(residue+i, 2520);
        java.util.List<Integer> offsets = java.util.List.of(0), primes = new java.util.ArrayList<>();
        int period = 1;
        // Extend the wheel of admissible offsets, preserving their order.
        for (int p : new int[]{2, 3, 5, 7, 11, 13, 17, 19}) {
            java.util.List<Integer> next = new java.util.ArrayList<>();
            for (int t = 0; t < p; ++t) {
                for (int r : offsets) {
                    int j = t*period+r;
                    long x = start-2520L*j;
                    int i = 0;
                    while (i < 9 && (x+i)/step[i]%p != 0) ++i;
                    if (i == 9) next.add(j);
                }
            }
            period *= p;
            offsets = next;
        }
        for (int p = 23; p <= 2000; ++p) {
            int d = 2;
            while (d*d <= p && p%d != 0) ++d;
            if (d*d > p) primes.add(p);
        }
        for (long b = 0; b < n/5040; b += period) {
            for (int j : offsets) {
                long x = start-2520*(b+j);
                if (x <= n/2) return 0;
                boolean ok = true;
                for (int p : primes) {
                    if ((x+8)%p <= 8) {
                        ok = false;
                        break;
                    }
                }
                if (!ok) continue;
                long total = 0;
                for (int i = 0; i < 9; ++i) {
                    long q = (x+i)/step[i];
                    if (!prime(q)) {
                        ok = false;
                        break;
                    }
                    total += q;
                }
                if (ok) return total;
            }
        }
        return 0;
    }

    static long solve(long n) {
        long best = Math.max(search(n, 311), search(n, 2201));
        // Certify that every excluded case is strictly worse.
        if (best <= 12499*((n+8)/2520+1)) throw new IllegalStateException("bound insufficient");
        return best;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
