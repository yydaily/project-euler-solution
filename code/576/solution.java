import java.math.BigInteger;

class Solver {
    static final long BASE = 1000000000000L;
    static final long SCALE = 1000000000000000000L;

    static record Event(long position, long change) {}

    static long point(long hi, long lo, long k) {
        long q = k*lo / BASE, r = k*lo % BASE;
        return (k*hi + q) % BASE * 1000000 + r/1000000;
    }

    static double solve(int n, long gap) {
        java.util.List<Event> events = new java.util.ArrayList<>();
        long total = 0;
        for (int p = 2; p <= n; ++p) {
            int d = 2;
            while (d*d <= p && p%d != 0) ++d;
            if (d*d <= p) continue;
            BigInteger u = BigInteger.TEN.pow(48).divide(BigInteger.valueOf(p)).sqrt();
            long hi = u.divide(BigInteger.valueOf(BASE)).longValueExact();
            long lo = u.mod(BigInteger.valueOf(BASE)).longValueExact();
            int a = 0, b = 0;
            for (int j = 1; a == 0 || b == 0; ++j) {
                long x = point(hi, lo, j);
                if (x <= 2 || SCALE-x <= 2 || Math.abs(x-gap) <= 2 ||
                    Math.abs(x-SCALE+gap) <= 2)
                    throw new ArithmeticException("precision");
                if (a == 0 && x < gap) a = j;
                if (b == 0 && x > SCALE-gap) b = j;
            }
            if (a+b >= 1000000) throw new ArithmeticException("range");
            total += a*hi;
            int k = a;
            long previous = 0;
            while (k != b) {
                long position, change;
                if (k > b) {
                    k -= b;
                    position = point(hi, lo, k) - gap;
                    change = -b*hi;
                } else {
                    position = point(hi, lo, k);
                    k += a;
                    change = a*hi;
                }
                if (position <= previous+2 || position >= SCALE-gap-2)
                    throw new ArithmeticException("order");
                previous = position;
                events.add(new Event(position, change));
            }
        }

        events.sort(java.util.Comparator.comparingLong(Event::position));
        long best = total, last = 0;
        for (Event event : events) {
            if (event.position - last <= 2)
                throw new ArithmeticException("precision");
            last = event.position;
            total += event.change;
            if (total > best) best = total;
        }
        return best/(double)BASE;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", solve(100, SCALE/50000));
    }
}
