class Solver {
    static long[] binom(int n, long mod) {
        long[] row = new long[n + 1];
        row[0] = 1;
        for (int i = 1; i <= n; ++i) {
            for (int j = i; j > 0; --j) row[j] = (row[j] + row[j - 1]) % mod;
        }
        return row;
    }

    static long countGaps(int total, int active, int freeCount, long mod) {
        int size = active + freeCount;
        long[] left = binom(active, mod), right = binom(freeCount, mod);
        long[] choices = new long[size + 1], dp = new long[size + 1];
        for (int a = 0; a <= active; a += 2) {
            for (int b = 0; b <= freeCount; ++b) {
                choices[a + b] = (choices[a + b] + left[a] * right[b]) % mod;
            }
        }
        dp[0] = 1;
        for (; total > 0; total /= 2) {
            long[] next = new long[size + 1];
            for (int carry = 0; carry <= size; ++carry) {
                for (int ones = (total ^ carry) & 1; ones <= size; ones += 2) {
                    int dest = (carry + ones) / 2;
                    next[dest] = (next[dest] + dp[carry] * choices[ones]) % mod;
                }
            }
            dp = next;
        }
        return dp[0];
    }

    // For even c, the first gap is active.
    static long wins(int n, int c, long mod) {
        int gaps = n - c - 1, k = c / 2 + 1;
        long all = (c + 1) * countGaps(gaps, 0, 2 * k, mod);
        long ordinary = countGaps(gaps, k, k, mod);
        long shifted = countGaps(gaps + 1, k, k, mod) - countGaps(gaps + 1, k - 1, k, mod);
        return ((all - ordinary - (c - 1) * shifted) % mod + mod) % mod;
    }

    static long solve() {
        final long p = 1000003, q = 1000033;
        long a = wins(1000000, 100, p), b = wins(1000000, 100, q);
        // 233341 is the inverse of p modulo q.
        return a + p * (((b - a + q) * 233341) % q);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
