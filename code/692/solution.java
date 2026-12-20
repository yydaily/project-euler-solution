class Solver {
    static long solve(long n) {
        long[] fib = new long[90], sums = new long[90];
        fib[0] = sums[0] = 1;
        fib[1] = 2;
        sums[1] = 3;
        int i = 1;
        while (fib[i]+fib[i-1] <= n) {
            sums[i+1] = sums[i]+sums[i-1]+fib[i];
            fib[i+1] = fib[i]+fib[i-1];
            ++i;
        }
        long ans = 0;
        for (; i >= 0; --i) {
            if (fib[i] <= n) {
                ans += sums[i];
                n -= fib[i];
            }
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(23416728348467685L));
    }
}
