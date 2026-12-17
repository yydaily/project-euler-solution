class Solver {
    public static void main(String[] args) {
        final int limit = 250_000;
        final long threshold = 10_000_000_000L;
        boolean[] composite = new boolean[limit + 1];
        int n = 0;
        for (int p = 2; p <= limit; p++) {
            if (composite[p])
                continue;
            n++;
            // For even n the remainder is 2. For odd n reduce 2n modulo p first.
            if (n % 2 == 1 && (2L * n % p) * p > threshold) {
                System.out.println(n);
                return;
            }
            if (p <= limit / p)
                for (int j = p * p; j <= limit; j += p)
                    composite[j] = true;
        }
        throw new IllegalStateException("Increase the sieve limit");
    }
}
