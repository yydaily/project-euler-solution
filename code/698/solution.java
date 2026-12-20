class Solver {
    static final int MOD = 123123123;

    static boolean valid(int n) {
        if (n == 1) return true;
        int[] freq = new int[3];
        for (; n > 0; n /= 10) {
            int d = n%10;
            if (d < 1 || d > 3) return false;
            ++freq[d-1];
        }
        for (int f : freq)
            if (f > 0 && !valid(f)) return false;
        return true;
    }

    static long solve(long rank) {
        for (int length = 1; ; ++length) {
            int w = length+1;
            boolean[] allowed = new boolean[w];
            for (int i = 0; i <= length; ++i) allowed[i] = valid(i);
            long[] dp = new long[w*w*w];
            for (int a = length; a >= 0; --a)
                for (int b = length-a; b >= 0; --b)
                    for (int c = length-a-b; c >= 0; --c) {
                        int i = (a*w+b)*w+c;
                        if (a+b+c == length)
                            dp[i] = allowed[a] && allowed[b] && allowed[c] ? 1 : 0;
                        else
                            dp[i] = Math.min(rank, dp[i+w*w]+dp[i+w]+dp[i+1]);
                    }
            if (rank > dp[0]) {
                rank -= dp[0];
                continue;
            }
            int[] step = {w*w, w, 1};
            int prefix = 0;
            long ans = 0;
            for (int i = 0; i < length; ++i) {
                for (int d = 0; d < 3; ++d) {
                    long size = dp[prefix+step[d]];
                    if (rank <= size) {
                        prefix += step[d];
                        ans = (10*ans+d+1)%MOD;
                        break;
                    }
                    rank -= size;
                }
            }
            return ans;
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(111111111111222333L));
    }
}
