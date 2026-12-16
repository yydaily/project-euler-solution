import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final int mod = 1_000_000;
        int[] partitions = new int[1024];
        partitions[0] = 1;
        for (int n = 1; ; n++) {
            long total = 0;
            for (int k = 1; ; k++) {
                int first = k * (3 * k - 1) / 2;
                if (first > n)
                    break;
                // The two offsets for k have the same sign.
                int pair = partitions[n - first];
                if (first + k <= n)
                    pair += partitions[n - first - k];
                total += k % 2 == 1 ? pair : -pair;
            }
            int residue = Math.floorMod(total, mod);
            if (residue == 0) {
                System.out.println(n);
                return;
            }
            if (n == partitions.length)
                partitions = Arrays.copyOf(partitions, n * 2);
            partitions[n] = residue;
        }
    }
}
