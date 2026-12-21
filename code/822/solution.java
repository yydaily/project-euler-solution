import java.util.PriorityQueue;

class Solver {
    static final long MOD = 1234567891;

    static long power(long a, long e, long m) {
        long r = 1;
        while (e > 0) {
            if (e%2 == 1) r = r*a%m;
            a = a*a%m;
            e /= 2;
        }
        return r;
    }

    static long solve(int n, long rounds) {
        PriorityQueue<Integer> heap = new PriorityQueue<>();
        for (int i = 2; i <= n; ++i) heap.add(i);
        while (rounds > 0 && heap.peek()*heap.peek() < n) {
            int v = heap.peek();
            heap.remove();
            heap.add(v*v);
            --rounds;
        }
        long e = power(2, rounds/(n-1), MOD-1);
        int extra = (int)(rounds%(n-1));
        long sum = 0;
        for (int i = 0; i < n-1; ++i) {
            long v = power(heap.peek(), e, MOD);
            heap.remove();
            sum = (sum + (i < extra ? v*v : v))%MOD;
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000, 10000000000000000L));
    }
}
