class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    static long fourth(long x) {
        return x*x*x*x;
    }

    static long solve(long n) {
        long total = 0;
        for (long a = 1; fourth(a) <= n; a += 2) {
            long u = fourth(a);
            for (long b = a+2; u+fourth(b) <= 2*n; b += 2) {
                if (gcd(a,b) != 1) continue;
                long v = fourth(b);
                total = (total + (v-u)/8 + a*b + (u+v)/2) % 1000000000;
            }
            for (long b = 1; 4*(u+4*fourth(b)) <= n; ++b) {
                if (gcd(a,b) != 1) continue;
                long v = 4*fourth(b);
                total = (total + Math.abs(u-v) + 4*a*b + 4*(u+v)) % 1000000000;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
