class Solver {
    static long solve(int n) {
        final long mod = 987654319;
        long[] expected = new long[n+1];
        expected[0] = 1;
        for (int k = 1; k <= n; ++k) {
            long sum = 0;
            for (int left = 0; left < k; ++left)
                sum = (sum+expected[left]*expected[k-1-left])%mod;
            expected[k] = (2*k-1)*sum%mod;
        }
        return expected[n];
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
