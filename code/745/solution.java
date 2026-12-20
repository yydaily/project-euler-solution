class Solver {
    static long solve(long n) {
        final int bound = (int) Math.sqrt(n);
        final long mod = 1000000007;
        long[] jordan = new long[bound + 1];
        for (int d = 1; d <= bound; ++d) jordan[d] = (long) d * d;
        for (int p = 2; p <= bound; ++p) {
            long square = (long) p * p;
            if (jordan[p] != square) continue;
            for (int j = p; j <= bound; j += p)
                jordan[j] -= jordan[j] / square;
        }
        long total = 0;
        for (long d = 1; d <= bound; ++d)
            total += jordan[(int) d] * (n / (d * d)) % mod;
        return total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000000L));
    }
}
