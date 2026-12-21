class Solver {
    static final long MOD = 1000000007;

    static long power2(long e) {
        long x = 2, y = 1;
        for (; e > 0; e /= 2) {
            if (e % 2 == 1) y = y*x % MOD;
            x = x*x % MOD;
        }
        return y;
    }

    static long quotient(long u, long v) {
        long base = power2(v), block = 1, total = 0;
        for (long q = u/v; q > 0; q /= 2) {
            if (q % 2 == 1) total = (total*base + block) % MOD;
            block = block * (1 + base) % MOD;
            base = base*base % MOD;
        }
        return power2(u%v) * total % MOD;
    }

    // Capacities 2^u - 1 and 2^v - 1, u > v, gcd(u, v) = 1.
    static long pours(long u, long v) {
        long a = 1, b = 1;
        while (v > 1) {
            long c = (a + quotient(u, v)*b) % MOD;
            long r = u % v;
            a = b;
            b = c;
            u = v;
            v = r;
        }
        return (2*b + MOD - 2) % MOD;
    }

    static long solve(int limit) {
        boolean[] composite = new boolean[limit];
        java.util.ArrayList<Long> powers = new java.util.ArrayList<>();
        long total = 0;
        for (int p = 2; p < limit; ++p) {
            if (composite[p]) continue;
            for (int j = p*p; j < limit; j += p) composite[j] = true;
            long u = (long)p*p*p*p*p;
            for (long v : powers) total += pours(u, v);
            powers.add(u);
        }
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
