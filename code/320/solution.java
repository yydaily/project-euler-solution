class Solver {
    static final long POWER = 1234567890;
    static final long MOD = 1000000000000000000L;

    static long inverse(int p, long target) {
        // A block of p^j contributes weight = 1 + p + ... + p^(j-1).
        long weight = 1;
        while (weight * p + 1 <= target) weight = weight * p + 1;
        long result = 0;
        while (target > 0) {
            result += (target / weight) * (weight * (p - 1) + 1);
            target %= weight;
            weight /= p;
        }
        return result;
    }

    static long solve(int limit) {
        int[] divisor = new int[limit + 1];
        for (int p = 2; p <= limit; ++p) {
            if (divisor[p] != 0) continue;
            for (int j = p; j <= limit; j += p) divisor[j] = p;
        }

        long[] need = new long[limit + 1];
        long best = 0, total = 0;
        for (int i = 2; i <= limit; ++i) {
            int x = i;
            while (x > 1) {
                int p = divisor[x];
                while (x % p == 0) {
                    need[p] += POWER;
                    x /= p;
                }
                // The base-p digit sum of best is at most 64*(p-1).
                if ((need[p] + 64) * (p - 1) > best) best = Math.max(best, inverse(p, need[p]));
            }
            if (i >= 10) total = (total + best) % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
