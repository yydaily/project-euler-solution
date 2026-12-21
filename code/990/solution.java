class Solver {
    static final long MOD = 1000000007;
    static long[][][][] memo = new long[26][26][51][52];
    static long[][][] dist = new long[26][26][226];
    static long[][] choose = new long[26][26];

    static long countWays(int a, int b, int carry, int budget) {
        if (a < b) return countWays(b,a,-carry,budget);
        if (a == 0) return carry == 0 ? 1 : 0;
        long known = memo[a][b][carry+25][budget];
        if (known != 0) return known-1;
        int t = a+b, left = budget-t;
        long total = 0;
        for (int i = 0; i <= a && i <= left; ++i) {
            for (int j = 0; j <= b && i+j <= left; ++j) {
                int shift = carry+a-i-9*b;
                long value = 0;
                for (int r = (10-shift%10)%10; r <= 8*t+i+j; r += 10) {
                    long sub = countWays(i,j,(r+shift)/10,left);
                    value = (value + dist[t][i+j][r]*sub) % MOD;
                }
                total = (total + choose[a][i]*choose[b][j]%MOD*value) % MOD;
            }
        }
        memo[a][b][carry+25][budget] = total+1;
        return total;
    }

    static long solve(int n) {
        dist[0][0][0] = 1;
        choose[0][0] = 1;
        for (int t = 1; t <= (n+1)/2; ++t) {
            choose[t][0] = 1;
            for (int c = 1; c <= t; ++c)
                choose[t][c] = choose[t-1][c-1] + choose[t-1][c];
            for (int c = 0; c <= t; ++c) {
                int p = c > 0 ? c-1 : 0;
                for (int r = 0; r <= 8*(t-1)+p; ++r)
                    for (int digit = 0; digit <= (c > 0 ? 9 : 8); ++digit)
                        dist[t][c][r+digit] = (dist[t][c][r+digit]+dist[t-1][p][r]) % MOD;
            }
        }
        long total = 0;
        for (int k = 2; k <= (n+1)/2; ++k)
            for (int a = 1; a < k; ++a)
                total += countWays(a,k-a,0,n+1-k);
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(50));
    }
}
