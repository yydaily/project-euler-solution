class Solver {
    static final int MOD = 500500507;

    static long solve(int count) {
        int limit = 16*count;
        int root = (int)Math.sqrt(limit);
        // Index i represents the odd number 2*i+1.
        boolean[] excluded = new boolean[limit/2];
        for (int p = 3; p <= root; p += 2) {
            if (excluded[p/2]) continue;
            for (int j = p*p/2; j < limit/2; j += p) excluded[j] = true;
        }

        // Restore powers of odd primes, in descending order of the bases.
        for (int p = (root-1)|1; p >= 3; p -= 2) {
            if (excluded[p/2]) continue;
            for (long power = (long)p*p; power <= limit; power *= power)
                excluded[(int)(power/2)] = false;
        }

        // Merge the even candidates 2, 4, 16, ... into the ordered stream.
        long result = 1, even = 2;
        for (int i = 1; i <= limit/2; i++) {
            if (i < limit/2 && excluded[i]) continue;
            int odd = 2*i+1;
            while (even < odd) {
                result = result*even%MOD;
                if (--count == 0) return result;
                even *= even;
            }
            if (i == limit/2) break;
            result = result*odd%MOD;
            if (--count == 0) return result;
        }
        throw new IllegalArgumentException("sieve bound too small");
    }

    public static void main(String[] args) {
        System.out.println(solve(500500));
    }
}
