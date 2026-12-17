import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final int minimum = 50, limit = 1_000_000;
        long[] recent = new long[minimum];
        Arrays.fill(recent, 1);
        long ways = 1, red = 1;
        for (int n = minimum; ; n++) {
            ways += red;
            if (ways > limit) {
                System.out.println(n);
                return;
            }
            // Read F(n - minimum) before replacing it with F(n).
            red += recent[n % minimum];
            recent[n % minimum] = ways;
        }
    }
}
