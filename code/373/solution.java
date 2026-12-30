class Solver {
    static long visit(int[] primes, int n, int start, long d, long pairs, long single, long equal) {
        long total = 0;
        for (int i = start; i < primes.length; ++i) {
            long p = primes[i], value = d * p;
            if (value > n) break;
            for (int e = 1; value <= n; ++e, value *= p) {
                // Local differences from exponent e-1 to e.
                long h = pairs * 6 * e, g = single * 2;
                long u = e % 2 == 1 ? 0 : equal * 2;
                long count = (2*h - 3*g + 3*u) / 6;
                long q = n / value;
                total += count * value * (q * (q + 1) / 2);
                if (q > p) total += visit(primes, n, i + 1, value, h, g, u);
            }
        }
        return total;
    }

    static long solve(int n) {
        boolean[] composite = new boolean[n + 1];
        for (int p = 2; p*p <= n; ++p)
            if (!composite[p])
                for (int r = p*p; r <= n; r += p) composite[r] = true;

        int count = 0;
        for (int p = 5; p <= n; p += 4)
            if (!composite[p]) ++count;
        int[] primes = new int[count];
        int i = 0;
        for (int p = 5; p <= n; p += 4)
            if (!composite[p]) primes[i++] = p;
        return visit(primes, n, 0, 1, 1, 1, 1);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
