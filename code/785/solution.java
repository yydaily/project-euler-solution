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
        for (long step = 1; step <= 19; step *= 19) {
            long bound = 4*step*n;
            for (long b = 1; 81*b*b <= bound; ++b) {
                for (long a = (9*b/step+1)*step; ; a += step) {
                    long z = 5*a*a - 34*a*b + 57*b*b;
                    if (z > bound) break;
                    if (step == 1 && a%19 == 0) continue;
                    long scale = step * (a%2 == 1 && b%2 == 1 ? 4 : 1);
                    if (z > scale*n) continue;
                    long x = 4*a*b, y = 3*a*a - 34*a*b + 95*b*b;
                    if (x <= y && gcd(a,b) == 1) total += (x+y+z)/scale;
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000));
    }
}
