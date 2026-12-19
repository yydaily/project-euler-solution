class Solver {
    static final int MOD = 500500507;

    static long solve(int count) {
        int limit = 16*count;
        int root = (int)Math.sqrt(limit);
        boolean[] excluded = new boolean[limit+1];
        for (int p = 2; p <= root; p++) {
            if (excluded[p]) continue;
            for (int j = p*p; j <= limit; j += p) excluded[j] = true;
        }

        // Visit primes in reverse so newly marked powers are never used as bases.
        for (int p = root; p >= 2; p--) {
            if (excluded[p]) continue;
            for (long power = (long)p*p; power <= limit; power *= power)
                excluded[(int)power] = false;
        }

        long result = 1;
        for (int i = 2; i <= limit; i++) {
            if (excluded[i]) continue;
            result = result*i%MOD;
            if (--count == 0) return result;
        }
        throw new IllegalArgumentException("sieve bound too small");
    }

    public static void main(String[] args) {
        System.out.println(solve(500500));
    }
}
