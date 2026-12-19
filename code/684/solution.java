class Solver {
    static final long MOD = 1000000007;

    static long prefix(long k) {
        long power = 1, base = 10, r = k%9;
        for (long q = k/9; q > 0; q /= 2) {
            if (q%2 == 1) power = power*base % MOD;
            base = base*base % MOD;
        }
        return ((6+r*(r+3)/2)*power - k%MOD - 6 + 2*MOD) % MOD;
    }

    static long solve() {
        long a = 0, b = 1, ans = 0;
        for (int i = 2; i <= 90; ++i) {
            long next = a+b;
            a = b;
            b = next;
            ans += prefix(b);
        }
        return ans % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
