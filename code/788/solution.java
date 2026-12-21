class Solver {
    static long solve(int n) {
        final long mod = 1000000007;
        long[] inv = new long[n/2+1];
        long count = 0, total = 0, tie = 1;
        for (int len = 1; len <= n; ++len) {
            if (len % 2 == 1) {
                count = (10*count + tie) % mod;
            } else {
                int m = len/2;
                inv[m] = m == 1 ? 1 : mod - mod/m*inv[(int)(mod%m)] % mod;
                long half = tie * (9*(2*m-1)) % mod * inv[m] % mod;
                tie = 2*half % mod;
                count = (10*count + mod - half) % mod;
            }
            total = (total + 9*count) % mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2022));
    }
}
