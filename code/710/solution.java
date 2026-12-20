class Solver {
    static int solve() {
        final int mod = 1000000;
        int prev = 1, older = 0, prefix = 1, total = 1;
        for (int m = 1; ; ++m) {
            // Count compositions of m without a part equal to two.
            int current = (prefix-older+mod)%mod;
            prefix = (prefix+current)%mod;
            total = 2*total%mod;
            int odd = (total-prefix+mod)%mod;
            int even = (odd+prev)%mod;
            if (2*m > 42 && even == 0) return 2*m;
            if (2*m+1 > 42 && odd == 0) return 2*m+1;
            older = prev;
            prev = current;
        }
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
