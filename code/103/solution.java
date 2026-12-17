import java.math.BigInteger;

class Solver {
    // The six-element optimum has sum 115 and middle element 20.
    private int bestSum = 115 + 7 * 20 + 1;
    private final int[] a = new int[7];
    private int[] best;

    private void search(int i, int start, int total, BigInteger sums) {
        if (i == 7) {
            bestSum = total;
            best = a.clone();
            return;
        }
        int left = 7 - i;
        for (int x = start; total + left * x + left * (left - 1) / 2 < bestSum; x++) {
            // Complete the prefix as cheaply as possible: x, x+1, ...
            for (int j = i; j < 7; j++)
                a[j] = x + j - i;
            int small = a[0], large = 0;
            for (int k = 1; k <= i && k <= 3; k++) {
                small += a[k];
                large += a[7 - k];
                if (small <= large)
                    return;
            }
            BigInteger shifted = sums.shiftLeft(x);
            if (sums.and(shifted).signum() == 0)
                search(i + 1, x + 1, total + x, sums.or(shifted));
        }
    }

    public static void main(String[] args) {
        Solver solver = new Solver();
        solver.search(0, 1, 0, BigInteger.ONE);
        for (int x : solver.best)
            System.out.print(x);
        System.out.println();
    }
}
