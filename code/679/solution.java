class Solver {
    static long solve(int n) {
        if (n < 4) return 0;
        String[] words = {"FREE", "FARE", "AREA", "REEF"};
        int[] hit = new int[256];
        for (int i = 0; i < 4; ++i) {
            int code = 0;
            for (char c : words[i].toCharArray())
                code = 4*code + "AEFR".indexOf(c);
            hit[code] = 1 << i;
        }
        long[][] dp = new long[64][16];
        for (int i = 0; i < 64; ++i) dp[i][0] = 1;
        for (int length = 3; length < n; ++length) {
            long[][] next = new long[64][16];
            for (int code = 0; code < 256; ++code) {
                int bit = hit[code];
                for (int mask = 0; mask < 16; ++mask)
                    if ((mask & bit) == 0)
                        next[code%64][mask | bit] += dp[code/4][mask];
            }
            dp = next;
        }
        long ans = 0;
        for (int i = 0; i < 64; ++i) ans += dp[i][15];
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(30));
    }
}
