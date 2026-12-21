class Solver {
    static long gcd(long a, long b) {
        return b == 0 ? a : gcd(b, a%b);
    }

    static long inverse(long a, long b) {
        if (a == 1) return 1;
        return (1 - b * inverse(b % a, a)) / a;
    }

    static long solve(int digits) {
        long limit = 1, total = 0, base = 1;
        for (int i = 0; i < digits; ++i) limit *= 10;
        for (int d = 1; d <= (digits+1)/2; ++d) {
            base *= 10;
            long m = base-1;
            for (long v = 1; v*v <= m; ++v) {
                if (m%v != 0 || gcd(v, m/v) != 1) continue;
                for (int side = 0; side < 2; ++side) {
                    long a = side == 0 ? v : m/v, b = m/a;
                    long x = b == 1 ? m : a*((inverse(a%b, b)+b)%b);
                    long square = x*x;
                    if (square >= base && square < limit && square%base >= base/10)
                        total += square;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(16));
    }
}
