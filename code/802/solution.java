class Solver {
    static final int MOD = 1020340567;

    static int solve(int n) {
        int r = (int)Math.sqrt(n), size = r + n/(r+1);
        int[] sums = new int[size+1];
        // Visit the distinct floor quotients of n in increasing order.
        for (int i = 1; i <= size; ++i) {
            int t = i <= r ? i : n/(size+1-i);
            long total = 1, base = 2;
            for (int e = t; e > 0; e /= 2) {
                if (e%2 == 1) total = total*base % MOD;
                base = base*base % MOD;
            }
            for (int left = 2; left <= t; ) {
                int q = t/left, right = t/q;
                int index = q <= r ? q : size+1-n/q;
                total -= (long)(right-left+1)*sums[index];
                left = right+1;
            }
            sums[i] = (int)((total % MOD + MOD) % MOD);
        }
        return sums[size];
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
