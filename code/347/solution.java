class Solver {
    static long solve(int limit) {
        int bound = limit / 2;
        boolean[] composite = new boolean[bound + 1];
        int[] primes = new int[bound / 2 + 1];
        int count = 0;
        long[] prefix = new long[primes.length + 1];
        for (int p = 2; p <= bound; ++p) {
            if (composite[p]) continue;
            primes[count] = p;
            prefix[count + 1] = prefix[count] + p;
            ++count;
            if (p <= bound / p) {
                for (int j = p * p; j <= bound; j += p) composite[j] = true;
            }
        }

        long total = 0;
        int end = count, split = end;
        for (int i = 0; i < end; ++i) {
            int p = primes[i];
            if (p * p > limit) break;
            // Both upper bounds decrease as p increases.
            while (primes[end - 1] > limit / p) --end;
            while (split > i + 1 && primes[split - 1] > limit / (p * p)) --split;
            split = Math.max(split, i + 1);
            total += p * (prefix[end] - prefix[split]);
            for (int j = i + 1; j < split; ++j) {
                int q = primes[j];
                long x = 1L * p * q;
                while (x * q <= limit) x *= q;
                long best = x;
                while (x % q == 0) {
                    best = Math.max(best, x);
                    x *= p;
                    if (x > limit) x /= q;
                }
                total += best;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
