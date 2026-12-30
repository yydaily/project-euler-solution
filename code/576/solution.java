import java.math.BigInteger;

class Solver {
    static final long BASE = 1000000000000L;
    static final long SCALE = 1000000000000000000L;

    static class Stream {
        final long hi, lo, a, b;
        long k, position, change;

        Stream(long hi, long lo, long a, long b) {
            this.hi = hi;
            this.lo = lo;
            this.a = k = a;
            this.b = b;
        }

        boolean advance(long gap) {
            if (k == b) return false;
            long previous = position;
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
            return true;
        }
    }

    static long point(long hi, long lo, long k) {
        long q = k*lo / BASE, r = k*lo % BASE;
        return (k*hi + q) % BASE * 1000000 + r/1000000;
    }

    static double solve(int n, long gap) {
        var events = new java.util.PriorityQueue<Stream>(
            java.util.Comparator.comparingLong(e -> e.position));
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
            Stream stream = new Stream(hi, lo, a, b);
            if (stream.advance(gap)) events.add(stream);
        }

        long best = total, last = 0;
        while (!events.isEmpty()) {
            Stream event = events.remove();
            if (event.position - last <= 2)
                throw new ArithmeticException("precision");
            last = event.position;
            total += event.change;
            if (total > best) best = total;
            if (event.advance(gap)) events.add(event);
        }
        return best/(double)BASE;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", solve(100, SCALE/50000));
    }
}
