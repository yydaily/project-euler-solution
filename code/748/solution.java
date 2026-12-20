class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long solve(long n) {
        long total = 0;
        for (long u = 1; 2*u*u*u*u <= n; ++u) {
            for (long v = 1 - u % 2; v < u; v += 2) {
                long c = u*u + v*v;
                if (2*c*c > n) break;
                if (gcd(u, v) != 1) continue;
                long real = u*u - v*v, imag = 2*u*v;
                for (int sign = 1; sign >= -1; sign -= 2) {
                    if (v == 0 && sign < 0) continue;
                    long x = Math.abs(2*real - sign*3*imag);
                    long y = Math.abs(2*imag + sign*3*real);
                    if (x % 13 == 0 && y % 13 == 0) continue;
                    long a = Math.min(x, y), b = Math.max(x, y);
                    if (b * Math.max(a, c) <= n)
                        total = (total + (a+b)*c + a*b) % 1000000000;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%09d%n", solve(10000000000000000L));
    }
}
