import java.util.ArrayList;
import java.util.Arrays;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static final long MOD = 1_000_000_000L;
    static final String T = "0110100110010110";
    static final Integer[] order = new Integer[12];
    static final Map<Long, Long> totals = new HashMap<>();
    static final Map<Long, long[]> counts = new HashMap<>();

    static {
        // Positions 0..5 cover all six triples. Their two alignments give all 5-bit words.
        for (int i = 0; i < order.length; ++i) order[i] = i;
        Arrays.sort(order, Comparator.comparing(i -> T.substring(i, i + 5)));
    }

    // Number of positive terms with at most n bits.
    static long total(long n) {
        if (n <= 4) return new long[]{0, 1, 3, 6, 11}[(int) n];
        if (totals.containsKey(n)) return totals.get(n);
        long m = n / 2, w = 1 + 2 * (n % 2);
        long result = (4 - w) * total(m) + w * total(m + 1) - 4;
        totals.put(n, result);
        return result;
    }

    static List<Integer> groups(long n, String prefix) {
        List<Integer> starts = new ArrayList<>();
        String previous = "";
        for (int i : order) {
            String word = T.substring(i, i + (int) Math.min(n, 5));
            if (word.equals(previous) || !word.startsWith(prefix)) continue;
            starts.add(i);
            previous = word;
        }
        return starts;
    }

    // A group is determined by the prefix of its parent and the start parity.
    static long groupSize(long n, int i) {
        if (n <= 4) return 1;
        long m = (n + i % 2 + 1) / 2;
        long[] sizes = counts.computeIfAbsent(m, k -> new long[6]);
        int p = i / 2;
        if (sizes[p] == 0) {
            for (int j : groups(m, T.substring(p, p + 3))) sizes[p] += groupSize(m, j);
        }
        return sizes[p];
    }

    // Find an occurrence of the word at the given one-based lexicographic rank.
    static long locate(long n, String prefix, long rank) {
        for (int i : groups(n, prefix)) {
            long size = groupSize(n, i);
            if (rank <= size) {
                if (n <= 4) return i;
                long parent = locate((n + i % 2 + 1) / 2, T.substring(i / 2, i / 2 + 3), rank);
                return 2 * parent + i % 2;
            }
            rank -= size;
        }
        throw new IllegalArgumentException("invalid rank");
    }

    // Evaluate the first n blocks, combining pairs via 0 -> 01 and 1 -> 10.
    static long first(long n, long zero, long one, long shift) {
        if (n == 0) return 0;
        long m = n / 2;
        long value = first(m, (zero * shift + one) % MOD, (one * shift + zero) % MOD,
                           shift * shift % MOD);
        if (n % 2 == 1) {
            long block = Long.bitCount(m) % 2 == 1 ? one : zero;
            value = (value * shift + block) % MOD;
        }
        return value;
    }

    static long term(long rank) {
        if (rank == 0) return 0;
        long lo = 1, hi = 1;
        while (total(hi) < rank) hi *= 2;
        while (lo < hi) {
            long mid = (lo + hi) / 2;
            if (total(mid) < rank) lo = mid + 1;
            else hi = mid;
        }
        long start = locate(lo, "1", rank - total(lo - 1));
        long shift = 1, power = 2;
        for (long n = lo; n > 0; n /= 2) {
            if (n % 2 == 1) shift = shift * power % MOD;
            power = power * power % MOD;
        }
        return (first(start + lo, 0, 1, 2) + MOD - first(start, 0, 1, 2) * shift % MOD) % MOD;
    }

    public static void main(String[] args) {
        long sum = 0, rank = 1;
        for (int k = 1; k <= 18; ++k) {
            rank *= 10;
            sum += term(rank);
        }
        System.out.printf("%09d%n", sum % MOD);
    }
}
