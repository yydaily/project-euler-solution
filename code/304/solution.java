class Solver {
    static final long MOD = 1234567891011L;
    static final int BLOCK = 4000000;

    // Only needed for the initial fast doubling. Products can exceed 64 bits.
    static long multiply(long a, long b) {
        long result = 0;
        while (b > 0) {
            if (b % 2 == 1)
                result = (result + a) % MOD;
            a = (2 * a) % MOD;
            b /= 2;
        }
        return result;
    }

    static boolean[] sieve(long low) {
        long high = low + BLOCK;
        int bound = (int) Math.sqrt(high - 1);
        // The base sieve stores odd 2*i+1. Keep full offsets in the interval.
        boolean[] composite = new boolean[(bound + 1) / 2], marked = new boolean[BLOCK];
        for (long n = low; n < 2 && n < high; ++n) marked[(int) (n - low)] = true;
        for (long n = Math.max(4L, low + (low & 1)); n < high; n += 2)
            marked[(int) (n - low)] = true;
        for (int p = 3; p <= bound; p += 2) {
            if (composite[p / 2])
                continue;
            long square = (long) p * p;
            for (long j = square; j <= bound; j += 2 * p)
                composite[(int) (j / 2)] = true;
            long start = Math.max(square, (low + p - 1) / p * p);
            if (start % 2 == 0) start += p;
            for (long j = start; j < high; j += 2L * p)
                marked[(int) (j - low)] = true;
        }
        return marked;
    }

    static long solve(long low, int needed) {
        long a = 0, b = 1;
        long bit = 1;
        while (bit <= low / 2)
            bit *= 2;
        for (; bit > 0; bit /= 2) {
            long c = multiply(a, (2 * b - a + MOD) % MOD);
            long d = (multiply(a, a) + multiply(b, b)) % MOD;
            a = (low & bit) == 0 ? c : d;
            b = (low & bit) == 0 ? d : (c + d) % MOD;
        }
        long total = 0;
        while (needed > 0) {
            boolean[] marked = sieve(low);
            for (int i = 0; i < BLOCK; ++i) {
                if (!marked[i]) {
                    total = (total + a) % MOD;
                    if (--needed == 0)
                        break;
                }
                long next = (a + b) % MOD;
                a = b;
                b = next;
            }
            low += BLOCK;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000000001L, 100000));
    }
}
