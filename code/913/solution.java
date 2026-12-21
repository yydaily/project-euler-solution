import java.util.ArrayList;
import java.util.Map;
import java.util.HashMap;

class Solver {
    static long power(long a, long e, long m) {
        long value = 1;
        a %= m;
        while (e > 0) {
            if (e % 2 == 1) value = value*a % m;
            a = a*a % m;
            e /= 2;
        }
        return value;
    }

    static long orderOf(long a, long q, long phi) {
        long order = phi, x = phi;
        for (long p = 2; p*p <= x; ++p) {
            if (x % p != 0) continue;
            while (x % p == 0) x /= p;
            while (order % p == 0 && power(a, order/p, q) == 1) order /= p;
        }
        if (x > 1 && power(a, order/x, q) == 1) order /= x;
        return order;
    }

    static class Cycle {
        long length, count;

        Cycle(long len, long num) {
            length = len;
            count = num;
        }
    }

    static long gcd(long a, long b) {
        return b == 0 ? a : gcd(b,a%b);
    }

    static long swaps(long rows, long x) {
        Map<Long,Integer> powers = new HashMap<>();
        for (long part : new long[]{x-1, x+1, x*x+1}) {
            for (long p = 2; p*p <= part; ++p) {
                while (part % p == 0) {
                    powers.merge(p,1,Integer::sum);
                    part /= p;
                }
            }
            if (part > 1) powers.merge(part,1,Integer::sum);
        }
        ArrayList<Cycle> cycles = new ArrayList<>();
        cycles.add(new Cycle(1,1));
        for (long p : powers.keySet()) {
            int e = powers.get(p);
            long q = 1;
            int old = cycles.size();
            for (int k = 1; k <= e; ++k) {
                q *= p;
                long phi = q-q/p, order = orderOf(rows,q,phi);
                for (int i = 0; i < old; ++i) {
                    Cycle a = cycles.get(i);
                    long g = gcd(a.length,order);
                    cycles.add(new Cycle(a.length/g*order, a.count*(phi/order)*g));
                }
            }
        }
        long result = x*x*x*x-1;
        for (Cycle a : cycles) result -= a.count;
        return result;
    }

    static long solve() {
        long sum = 0;
        for (long n = 2; n <= 100; ++n)
            for (long m = n; m <= 100; ++m)
                sum += swaps(n*n*n*n,n*m);
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
