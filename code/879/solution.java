class Solver {
    static long solve(int size) {
        int n = size * size;
        int[][] middle = new int[n][n];
        for (int i = 0; i < n; ++i) {
            for (int j = 0; j < n; ++j) {
                int dx = j / size - i / size, dy = j % size - i % size;
                for (int k = 0; k < n; ++k) {
                    int x = k / size - i / size, y = k % size - i % size;
                    if (x*dy == y*dx && x*(x-dx) + y*(y-dy) < 0)
                        middle[i][j] |= 1 << k;
                }
            }
        }
        long[] dp = new long[(1 << n) * n];
        for (int i = 0; i < n; ++i) dp[(1 << i)*n + i] = 1;
        long total = 0;
        for (int mask = 1; mask < (1 << n); ++mask) {
            for (int i = 0; i < n; ++i) {
                long ways = dp[mask*n + i];
                if (ways == 0) continue;
                for (int j = 0; j < n; ++j) {
                    int bit = 1 << j;
                    if ((mask & bit) != 0 || (middle[i][j] & ~mask) != 0) continue;
                    dp[(mask | bit)*n + j] += ways;
                    total += ways;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(4));
    }
}
