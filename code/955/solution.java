import java.util.ArrayList;
class Solver {
    static ArrayList<Long> divisors(long n) {
        ArrayList<Long> factors = new ArrayList<>();
        factors.add(1L);
        for (long p = 2; p*p <= n; p += (p == 2 ? 1 : 2)) {
            int base = factors.size();
            long power = 1;
            while (n % p == 0) {
                power *= p;
                n /= p;
                for (int i = 0; i < base; ++i)
                    factors.add(factors.get(i) * power);
            }
        }
        if (n > 1) {
            int base = factors.size();
            for (int i = 0; i < base; ++i)
                factors.add(factors.get(i) * n);
        }
        return factors;
    }

    static long solve(int target) {
        long k = 2, index = 0;
        for (int step = 1; step < target; ++step) {
            long a = 1, b = 1;
            ArrayList<Long> other = divisors(k+1);
            for (long x : divisors(k)) {
                for (long y : other) {
                    if (x > (k-1)/y || x*y <= a*b) continue;
                    if (x*y % 2 == 1 || (k/x % 2 == 1 && (k+1)/y % 2 == 1)) {
                        a = x;
                        b = y;
                    }
                }
            }
            long d = a*b;
            long quotient = (k/a)*((k+1)/b);
            k = (quotient+d-1)/2;
            index += k-d;
        }
        return index;
    }

    public static void main(String[] args) {
        System.out.println(solve(70));
    }
}
