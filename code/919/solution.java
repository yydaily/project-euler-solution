class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return Math.abs(a);
    }

    static long solve(long limit) {
        long total = 0;
        for (int s = -1; s <= 1; s += 2) {
            for (long q = 1; q*q <= 8*limit; ++q) {
                // 4p + sq > 0 and c <= b.
                for (long p = (s == 1 ? -(q-1)/4 : q/4+1);
                     2*(p+q)*(p+q) <= (4-s)*q*q; ++p) {
                    long b = 2*(q*q - p*p);
                    long c = q*(4*p + s*q);
                    long a = b + p*(4*p + s*q);
                    if (gcd(p, q) != 1) continue;
                    long per = (a+b+c) / gcd(a, gcd(b, c));
                    long k = limit / per;
                    total += per*k*(k+1)/2;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
