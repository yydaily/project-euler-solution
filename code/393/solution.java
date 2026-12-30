import java.util.Arrays;

class Solver {
    static long count(int n) {
        if (n % 2 != 0) return 0;
        int size = 3;
        for (int i = 0; i < n; ++i) size *= 3;
        long[] dp = new long[size], next = new long[size];
        dp[0] = 1;
        for (int row = 0; row < n / 2; ++row) {
            int place = 3;
            for (int col = 0; col < n; ++col, place *= 3) {
                Arrays.fill(next, 0);
                for (int key = 0; key < size; ++key) {
                    long ways = dp[key];
                    if (ways == 0) continue;
                    int left = key % 3, top = key / place % 3;
                    int base = key - left - top * place;
                    if (left != 0 && top != 0) {
                        if (left != top) next[base] += ways;
                    } else if (left + top != 0) {
                        int v = left + top;
                        if (col + 1 < n) next[base + v] += ways;
                        next[base + v * place] += ways;
                    } else if (col + 1 < n) {
                        next[base + 1 + 2 * place] += ways;
                        next[base + 2 + place] += ways;
                    }
                }
                long[] swap = dp;
                dp = next;
                next = swap;
            }
        }
        // Reflect the top half and reverse all arrows to match the same boundary.
        long total = 0;
        for (long ways : dp) total += ways * ways;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(count(10));
    }
}
