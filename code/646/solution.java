import java.math.BigInteger;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.PriorityQueue;

class Solver {
    static final int MOD = 1000000007;
    record Divisor(BigInteger value, long weight) {}

    static class Group {
        final ArrayList<Divisor> values = new ArrayList<>();
        final ArrayList<BigInteger> factors = new ArrayList<>();

        Group() {
            values.add(new Divisor(BigInteger.ONE, 1));
            factors.add(BigInteger.ONE);
        }

        int size() { return values.size()*factors.size(); }

        void extend(int p, int e) {
            if (p >= 37) {
                int size = factors.size();
                BigInteger factor = BigInteger.valueOf(-p);
                for (int i = 0; i < size*e; i++)
                    factors.add(factors.get(i).multiply(factor));
            } else {
                int size = values.size();
                BigInteger factor = BigInteger.valueOf(p);
                values.ensureCapacity(size*(e+1));
                for (int i = 0; i < size*e; i++) {
                    Divisor x = values.get(i);
                    values.add(new Divisor(x.value.multiply(factor), -p*x.weight%MOD));
                }
            }
        }
    }

    // One cursor per fixed factor, ordered by the current divisor.
    static class Cursor {
        final BigInteger factor;
        final long signed;
        BigInteger value;
        long weight;
        int index;

        Cursor(BigInteger f) {
            factor = f.abs();
            signed = f.longValueExact();
        }
    }

    static class Stream {
        final Group group;
        final int step;
        final PriorityQueue<Cursor> queue;

        Stream(Group group, boolean reverse) {
            this.group = group;
            step = reverse ? -1 : 1;
            Comparator<Cursor> order = Comparator.comparing(c -> c.value);
            queue = new PriorityQueue<>(reverse ? order.reversed() : order);
            for (BigInteger f : group.factors)
                push(new Cursor(f), reverse ? group.values.size()-1 : 0);
        }

        void push(Cursor row, int i) {
            if (i < 0 || i >= group.values.size()) return;
            Divisor x = group.values.get(i);
            row.index = i;
            row.value = x.value.multiply(row.factor);
            row.weight = x.weight*row.signed%MOD;
            queue.add(row);
        }

        long advance() {
            Cursor row = queue.remove();
            long weight = row.weight;
            push(row, row.index+step);
            return weight;
        }
    }

    public static void main(String[] args) {
        Group a = new Group(), b = new Group();
        for (int p = 2; p <= 70; ++p) {
            boolean prime = true;
            for (int d = 2; d*d <= p; ++d) if (p%d == 0) prime = false;
            if (!prime) continue;
            int e = 0;
            for (int q = 70/p; q > 0; q /= p) e += q;
            if (a.size() > b.size()) {
                var temp = a;
                a = b;
                b = temp;
            }
            a.extend(p,e);
        }
        a.values.sort(Comparator.comparing(Divisor::value));
        b.values.sort(Comparator.comparing(Divisor::value));
        Stream left = new Stream(a,true), upper = new Stream(b,false), lower = new Stream(b,false);
        BigInteger high = BigInteger.TEN.pow(60), low = BigInteger.TEN.pow(20);
        long result = 0, subtotal = 0;
        while (!left.queue.isEmpty()) {
            BigInteger x = left.queue.peek().value;
            while (!upper.queue.isEmpty() && x.multiply(upper.queue.peek().value).compareTo(high) <= 0)
                subtotal = (subtotal+upper.advance())%MOD;
            while (!lower.queue.isEmpty() && x.multiply(lower.queue.peek().value).compareTo(low) < 0)
                subtotal = (subtotal-lower.advance())%MOD;
            result = (result+left.advance()*subtotal)%MOD;
        }
        System.out.println((result%MOD+MOD)%MOD);
    }
}
