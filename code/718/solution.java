class Solver {
    static long inverse(long x, long m) {
        long a = m, b = x, u = 0, v = 1;
        while (b != 0) {
            long q = a / b, r = a % b, w = u - q * v;
            a = b;
            b = r;
            u = v;
            v = w;
        }
        return (u % m + m) % m;
    }

    static long solve(int p) {
        final long mod = 1000000007;
        long a = 1, b = 1, c = 1;
        for (int j = 0; j < p; ++j) {
            a *= 17;
            b *= 19;
            c *= 23;
        }
        long step = b * inverse(c, a) % a, offset = a + b + c;
        long k = 0, best = 0, twice = 0;
        for (long i = 0; i < a; ++i) {
            // Either use only c or extend the previous minimum by b.
            if (c * k < best) best = c * k;
            long first = offset + best;
            long count = first / a, residue = first % a;
            twice = (twice + count * ((first - a + residue) % mod)) % mod;
            k = (k + step) % a;
            best += b;
        }
        return twice * ((mod + 1) / 2) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(6));
    }
}
