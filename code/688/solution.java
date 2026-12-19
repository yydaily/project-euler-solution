class Solver {
    static long solve(long n) {
        final long mod = 1000000007;
        long ans = 0;
        for (long k = 1; k*(k+1)/2 <= n; ++k) {
            long count = n-k*(k+1)/2+1;
            long q = count/k % mod, r = count%k;
            long triangle = q*(q+1)/2 % mod;
            ans = (ans+k*triangle+r*(q+1)) % mod;
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
