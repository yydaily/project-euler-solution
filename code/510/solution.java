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
        for (long y = 1; y*y*y*y <= n; y++) {
            for (long x = 1; x <= y; x++) {
                long square = (x+y)*(x+y);
                long b = y*y*square;
                if (b > n) break;
                if (gcd(x,y) != 1) continue;
                long a = x*x*square, c = x*x*y*y;
                long k = n/b;
                total += (a+b+c)*(k*(k+1)/2);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000));
    }
}
