import java.util.*;
class Solver {
    // Largest divisor at most sqrt(n).
    static long split(long n) {
        List<Long> div = new ArrayList<>();
        div.add(1L);
        long v = n, best = 1;
        for (long p = 2; v > 1; ++p) {
            if (p > v/p) p = v;
            int size = div.size();
            long power = 1;
            while (v % p == 0) {
                v /= p;
                power *= p;
                for (int i = 0; i < size; ++i) {
                    long x = div.get(i)*power;
                    if (x <= n/x) {
                        div.add(x);
                        best = Math.max(best, x);
                    }
                }
            }
        }
        return best;
    }

    static class Entry {
        long product, x;
        int j;

        Entry(long x, long y, int j) {
            this.product = Math.multiplyExact(x, y);
            this.x = x;
            this.j = j;
        }
    }

    static class Stream {
        Stream left, right;
        List<Long> values = new ArrayList<>();
        PriorityQueue<Entry> heap = new PriorityQueue<>(Comparator.comparingLong(e -> e.product));
        int rows, first;

        Stream(Stream left, Stream right) {
            this.left = left;
            this.right = right;
        }

        long get(int i) {
            while (values.size() <= i) values.add(next());
            return values.get(i);
        }

        long next() {
            if (left == null) {
                long n = values.isEmpty() ? 2 : values.get(values.size()-1)+1;
                for (;; ++n) {
                    boolean prime = true;
                    for (long p : values) {
                        if (p*p > n) break;
                        if (n % p == 0) {
                            prime = false;
                            break;
                        }
                    }
                    if (prime) return n;
                }
            }
            for (;;) {
                // Unopened rows have products at least x squared.
                long x = left.get(rows);
                while (heap.isEmpty() || x <= heap.peek().product/x) {
                    while (right.get(first) < x) ++first;
                    heap.add(new Entry(x, right.get(first), first));
                    x = left.get(++rows);
                }
                long n = heap.peek().product, best = split(n);
                boolean found = false;
                while (heap.peek().product == n) {
                    Entry e = heap.remove();
                    found |= best == e.x;
                    heap.add(new Entry(e.x, right.get(e.j+1), e.j+1));
                }
                if (found) return n;
            }
        }
    }

    static final Stream LEAF = new Stream(null, null);
    static final Map<List<Stream>, Stream> streams = new HashMap<>();

    static Stream shape(long n) {
        long x = split(n);
        if (x == 1) return LEAF;
        Stream a = shape(x), b = shape(n/x);
        return streams.computeIfAbsent(Arrays.asList(a, b), key -> new Stream(a, b));
    }

    static long solve() {
        long total = 0;
        for (int n = 2; n <= 31; ++n) {
            long v = 1;
            for (int i = n; i > 1; i -= 2) v *= i;
            total += shape(v).get(0);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
