class Solver {
    static final long MOD = 282475249;  // 7^10
    static final long HALF = (MOD + 1) / 2;

    // Greedy Fibonacci expansion. The last selected index fixes the rounding.
    static long floorRatio(long n) {
        long a = 1, b = 1, sum = 0;
        int index = 2, last = 0;
        while (b <= n) {
            long next = a + b;
            a = b;
            b = next;
            ++index;
        }
        while (n > 0) {
            long prev = b - a;
            b = a;
            a = prev;
            --index;
            if (b <= n) {
                sum += a;
                n -= b;
                last = index;
            }
        }
        return sum - (last % 2 == 0 ? 1 : 0);
    }

    static long triangle(long n) {
        n %= MOD;
        return n * (n + 1) / 2 % MOD;
    }

    static long squares(long n) {
        n %= MOD;
        return n * (n + 1) % MOD * (2 * n + 1) % MOD * ((5 * MOD + 1) / 6) % MOD;
    }

    static long norm(long x) {
        return (x % MOD + MOD) % MOD;
    }

    // Sums of a_i, a_i^2 and i*a_i, with a_i = floor(i/phi).
    static long[] moments(long n) {
        if (n == 0) return new long[]{0, 0, 0};
        long m = floorRatio(n);
        long[] sub = moments(m);
        long a = sub[0], b = sub[1], c = sub[2];
        long t = triangle(m), q = squares(m);
        n %= MOD;
        m %= MOD;
        return new long[]{
            norm(n * m - t - a),
            norm(n * m % MOD * m - 2 * q + t - 2 * c + a),
            norm(m * triangle(n) - (q + 2 * c + b + t + a) * HALF)
        };
    }

    static long solve(long n) {
        long[] s = moments(n);
        return norm((n - 1) % MOD * triangle(n) - s[2] - (s[0] + s[1]) * HALF);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
