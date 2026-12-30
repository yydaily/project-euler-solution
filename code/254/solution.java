class Solver {
    static long smallest(int sum) {
        long value = sum % 9;
        for (int j = 0; j < sum / 9; ++j) value = 10 * value + 9;
        return value;
    }

    // Move one unit to the left, then minimize the suffix.
    static long nextSum(long y) {
        return nextSum(y, 0);
    }

    static long nextSum(long y, long skipTo) {
        long place = 1;
        int suffix = 0;
        do {
            suffix += (int) (y % 10);
            place *= 10;
            y /= 10;
            // Skip a whole decimal block only if it ends before skipTo.
        } while (suffix == 0 || y % 10 == 9 || (y / 10 + 1) * (10 * place) <= skipTo);
        return (y + 1) * place + smallest(suffix - 1);
    }

    static boolean better(long[] a, long[] b) {
        if (a[0] != b[0]) return a[0] < b[0];
        for (int i = 1; i <= 9; ++i) {
            if (a[i] != b[i]) return a[i] > b[i];
        }
        return false;
    }

    static long sg(int sum) {
        long y = smallest(sum);
        long[] best = new long[10];
        best[0] = y / 362880 + 37;
        while (y <= best[0] * 362880) {
            long[] counts = new long[10];
            long rest = y, fact = 362880, skipTo = 0;
            for (int i = 9; i > 0; --i) {
                counts[i] = rest / fact;
                counts[0] += counts[i];  // Total length.
                rest %= fact;
                if (counts[0] > best[0] || (counts[0] == best[0] && rest != 0)) {
                    // Higher counts cannot change before the next (i+1)! multiple.
                    long block = fact * (i + 1);
                    skipTo = (y / block + 1) * block;
                    break;
                }
                fact /= i;
            }
            if (skipTo != 0) {
                y = nextSum(y, skipTo);
            } else {
                if (better(counts, best)) best = counts;
                y = nextSum(y);
            }
        }
        long result = 0;
        for (int i = 1; i <= 9; ++i) result += i * best[i];
        return result;
    }

    public static void main(String[] args) {
        long total = 0;
        for (int i = 1; i <= 150; ++i) total += sg(i);
        System.out.println(total);
    }
}
