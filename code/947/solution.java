import java.util.*;
class Solver {
    static final long mod = 999999893;
    static class Event {
        long period, count;
        Event(long d, long c) {
            period = d;
            count = c;
        }
    };

    static Event[][] events;
    static int[] power;

    static long gcd(long x, long y) {
        while (y != 0) {
            long r = x%y;
            x = y;
            y = r;
        }
        return x < 0 ? -x : x;
    }

    static long fixed(int d, int q) {
        long x = 0, y = 1;
        int bit = 1;
        while (2*bit <= d) bit *= 2;
        for (; bit > 0; bit /= 2) {
            long a = x*(2*y-x+q)%q, b = (x*x+y*y)%q;
            if ((d & bit) != 0) {
                x = b;
                y = (a+b)%q;
            } else {
                x = a;
                y = b;
            }
        }
        long g = gcd(x, y-1);
        if (g == 0) return 1L*q*q;
        long det = (y-x-1)*(y-1)-x*x;
        return gcd(g,q)*gcd(det/g,q);
    }

    static void prepare(int q, int p) {
        int base = p == 2 ? 3 : p == 5 ? 20 : (p%5 == 1 || p%5 == 4 ? p-1 : 2*(p+1));
        int bound = base*(q/p);
        List<Integer> ds = new ArrayList<>();
        List<Event> list = new ArrayList<>();
        for (int i = 1; i <= bound/i; ++i) {
            if (bound%i != 0) continue;
            ds.add(i);
            if (i*i != bound) ds.add(bound/i);
        }
        Collections.sort(ds);
        for (int d : ds) {
            long count = fixed(d, q);
            for (Event e : list)
                if (d%e.period == 0) count -= e.count;
            if (count != 0) list.add(new Event(d, count));
        }
        events[q] = list.toArray(new Event[0]);
    }

    static long combine(int m, long period) {
        if (m == 1) return period*period % mod;
        int q = power[m];
        long total = 0;
        for (Event e : events[q]) {
            long next = period/gcd(period,e.period)*e.period;
            total = (total + e.count%mod * combine(m/q, next)) % mod;
        }
        return total;
    }

    static long solve(int n) {
        power = new int[n+1];
        events = new Event[n+1][];
        for (int p = 2; p <= n; ++p) {
            if (power[p] != 0) continue;
            for (int q = p; ; q *= p) {
                for (int i = q; i <= n; i += q) power[i] = q;
                prepare(q, p);
                if (q > n/p) break;
            }
        }
        long total = 0;
        for (int m = 1; m <= n; ++m) total += combine(m, 1);
        return total % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
