import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        final int mod = 1_000_000;
        int[] partitions = new int[1024];
        partitions[0] = 1;
        int[] positive = new int[16], negative = new int[16];
        int addCount = 0, subCount = 0;
        int k = 1, first = 1, second = 2;
        for (int n = 1; ; n++) {
            // Activate each offset once, as soon as p(n - offset) is defined.
            if (n == first || n == second) {
                if (k % 2 == 1) {
                    if (addCount == positive.length)
                        positive = Arrays.copyOf(positive, addCount * 2);
                    positive[addCount++] = n;
                } else {
                    if (subCount == negative.length)
                        negative = Arrays.copyOf(negative, subCount * 2);
                    negative[subCount++] = n;
                }
                if (n == second) {
                    k++;
                    first = k * (3 * k - 1) / 2;
                    second = first + k;
                }
            }

            long total = 0;
            for (int i = 0; i < addCount; i++)
                total += partitions[n - positive[i]];
            for (int i = 0; i < subCount; i++)
                total -= partitions[n - negative[i]];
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
