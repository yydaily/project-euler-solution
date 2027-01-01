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
        final long[] divisors = {1, 3, 5, 15};
        for (int s = -1; s <= 1; s += 2) {
            for (long q = 1; q*q <= 8*limit; ++q) {
                long start = s == 1 ? -(q-1)/4 : q/4+1;
                long factor = q%2 == 0 ? 2 : 1, step = (4+s)*q;
                for (long divisor : divisors) {
                    if (gcd(q, divisor) != 1) continue;
                    long g = factor*divisor, last = g*limit/step-q;
                    // 4 is its own inverse modulo every divisor of 15.
                    long first = start + ((-4*s*q-start)%divisor + divisor)%divisor;
                    if (factor == 2 && first%2 == 0) first += divisor;
                    for (long p = first; p <= last && 2*(p+q)*(p+q) <= (4-s)*q*q; p += g) {
                        if (gcd(4*p+s*q, 15) != divisor || gcd(p, q) != 1) continue;
                        long per = step*(q+p)/g;
                        long k = limit/per;
                        total += per*k*(k+1)/2;
                    }
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
