class Solver {
    static long power(long exponent, long mod) {
        long x = 2, result = 1;
        for (; exponent > 0; exponent >>= 1) {
            if ((exponent & 1) != 0) result = result * x % mod;
            x = x * x % mod;
        }
        return result;
    }

    // Two base-p digits of 2^(p-1) modulo p^2.
    static long quotient(long p) {
        long lo = 1, hi = 0, bit = 1;
        while (bit <= (p - 1) / 2) bit *= 2;
        for (; bit > 0; bit >>= 1) {
            long factor = ((p - 1) & bit) == 0 ? 1 : 2;
            long product = factor * lo * lo;
            hi = (2 * factor * lo * hi + product / p) % p;
            lo = product % p;
        }
        return hi;
    }

    static long solve(int limit) {
        boolean[] composite = new boolean[limit];
        long total = 0;
        for (int p = 3; p < limit; p += 2) {
            if (composite[p]) continue;
            if ((long) p * p < limit)
                for (int j = p * p; j < limit; j += 2 * p) composite[j] = true;
            long a = power(power(p, p - 1), p);
            total += (a * quotient(p) + (a & 1)) % p;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
