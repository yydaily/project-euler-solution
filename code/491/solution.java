class Solver {
    static long solve() {
        // Temporarily distinguish the two copies of each digit.
        long[][] dp = new long[11][11];
        dp[0][0] = 1;
        for (int i = 0; i < 20; i++) {
            int digit = i%10;
            for (int k = 10; k > 0; k--)
                for (int r = 0; r < 11; r++)
                    dp[k][(r+digit)%11] += dp[k-1][r];
        }

        long fact = 1;
        for (int i = 2; i <= 10; i++) fact *= i;
        // Complementary selections have the same weight. One tenth start with 0.
        return dp[10][45%11]*fact*fact/(1<<10)*9/10;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
