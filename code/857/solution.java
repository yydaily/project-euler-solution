class Solver {
    static long solve(int n) {
        final long mod = 1000000007;
        final long four = 750000006, five = 700000005;  // 18/4! and 12/5!
        long a = 1, b = 0, c = 0, d = 0, e = 0, factorial = 1;
        for (int i = 1; i <= n; ++i) {
            long next = (a+b+c+four*d+five*e)%mod;
            e = d;
            d = c;
            c = b;
            b = a;
            a = next;
            factorial = factorial*i%mod;
        }
        return a*factorial%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
