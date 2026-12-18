import java.util.Comparator;
import java.util.PriorityQueue;

class Solver {
    record Node(long value, long p, long d, long e) {}

    public static void main(String[] args) {
        // d <= e, d*e = p*p+1. Both children have a larger product.
        PriorityQueue<Node> queue = new PriorityQueue<>(Comparator.comparingLong(Node::value));
        queue.add(new Node(6, 1, 1, 2));
        long last = 0;
        int remaining = 150000;
        while (!queue.isEmpty()) {
            Node v = queue.remove();
            if (v.value != last && --remaining == 0) {
                System.out.println(v.value);
                return;
            }
            last = v.value;
            for (long a : new long[]{v.d, v.e}) {
                long q = v.p + a, other = v.d + v.e + 2 * v.p;
                // No descendant of an overflowing product can fit either.
                if (q > Long.MAX_VALUE / (q + a) / (q + other)) continue;
                queue.add(new Node(q * (q + a) * (q + other), q, a, other));
            }
        }
    }
}
