class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long power(long base, int exp, long mod) {
        long result = 1;
        while (exp > 0) {
            if ((exp & 1) != 0) result = result*base % mod;
            base = base*base % mod;
            exp >>= 1;
        }
        return result;
    }

    static long solve(int n) {
        long total = 0;
        for (int m = 2; m < n; ++m) {
            long mod = 7*m + 10;
            long value = power(2, 2*m-1, mod) - power(3, m-1, mod);
            total += 6*gcd(mod, Math.abs(value));
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
