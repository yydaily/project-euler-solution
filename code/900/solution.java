class Solver {
    static long solve(int n) {
        final long mod = 900497239;
        if (n < 2) return 0;
        long older = 0, last = 2, sum = 2, power = 2;
        for (int m = 3; m <= n; ++m) {
            long block = (8*older + power*(2*power+4)) % mod;
            sum = (sum + block) % mod;
            older = last;
            last = block;
            power = 2*power % mod;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
