import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final int minimum = 3, length = 50;
        long[] recent = new long[minimum];
        Arrays.fill(recent, 1);
        long ways = 1, red = 1;
        for (int n = minimum; n <= length; n++) {
            ways += red;
            // Add endings with a new minimum-length block for the next row.
            red += recent[n % minimum];
            recent[n % minimum] = ways;
        }
        System.out.println(ways);
    }
}
