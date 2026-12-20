class Solver {
    static final long MOD = 1000000007;

    static long power(long x, int k) {
        long y = 1;
        for (; k > 0; k >>= 1) {
            if ((k & 1) != 0) y = y * x % MOD;
            x = x * x % MOD;
        }
        return y;
    }

    static long solve(int n) {
        int k = n / 2;
        long a = power(2, k), b = a * a % MOD, c = a * b % MOD;
        long regular = ((c - a) * 166666668 + b - a) % MOD;
        long special = (2 * (b - 1) * 333333336 - k) % MOD;
        long extra = n % 2 == 0 ? b : regular + c;
        return (regular + special + extra + 3 * MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(12345678));
    }
}
