import java.util.Arrays;

class Solver {
    static long singleColor(int length, int tile) {
        long[] recent = new long[tile];
        Arrays.fill(recent, 1);
        long ways = 1;
        for (int n = tile; n <= length; n++) {
            ways += recent[n % tile];
            recent[n % tile] = ways;
        }
        return ways - 1; // Exclude the all-grey row.
    }

    public static void main(String[] args) {
        System.out.println(singleColor(50, 2) + singleColor(50, 3) + singleColor(50, 4));
    }
}
