import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final int limit = 100_000;
        int[] rad = new int[limit + 1];
        Arrays.fill(rad, 1);
        for (int p = 2; p <= limit; p++) {
            if (rad[p] == 1)
                for (int n = p; n <= limit; n += p)
                    rad[n] *= p;
        }

        int[] count = new int[limit + 1];
        for (int n = 1; n <= limit; n++)
            count[rad[n]]++;

        // Skip whole groups, then resolve ties in increasing order of n.
        int rank = 10_000, value = 1;
        while (rank > count[value])
            rank -= count[value++];
        for (int n = 1; n <= limit; n++) {
            if (rad[n] == value && --rank == 0) {
                System.out.println(n);
                break;
            }
        }
    }
}
