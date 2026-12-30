import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static long[] subsetSums(List<Long> values) {
        long[] sums = new long[1 << values.size()];
        int size = 1;
        for (long value : values) {
            for (int i = 0; i < size; ++i) sums[size + i] = sums[i] + value;
            size *= 2;
        }
        return sums;
    }

    static List<Integer> candidates(int limit) {
        boolean[] removed = new boolean[limit + 1];
        for (int p = 2; p <= limit; ++p) {
            boolean prime = true;
            for (int d = 2; d * d <= p; ++d) {
                if (p % d == 0) prime = false;
            }
            if (!prime) continue;
            int q = p;
            while (q * p <= limit) q *= p;
            // Inspect only the highest remaining power of p, with at most 13 multiples.
            for (; q >= 6; q /= p) {
                List<Integer> group = new ArrayList<>();
                List<Long> residues = new ArrayList<>();
                for (int d = q; d <= limit; d += q) {
                    if (removed[d]) continue;
                    group.add(d);
                    int u = d / q, inv = 1;
                    while (u * u * inv % (p * p) != 1) ++inv;
                    residues.add((long) inv);
                }
                long[] sums = subsetSums(residues);
                int possible = 0;
                for (int mask = 0; mask < sums.length; ++mask) {
                    if (sums[mask] % (p * p) == 0) possible |= mask;
                }
                for (int i = 0; i < group.size(); ++i) {
                    if ((possible & (1 << i)) == 0) removed[group.get(i)] = true;
                }
                if (possible != 0) break;
            }
        }
        List<Integer> numbers = new ArrayList<>();
        for (int d = 2; d <= limit; ++d) {
            if (!removed[d]) numbers.add(d);
        }
        return numbers;
    }

    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        List<Integer> numbers = candidates(80);
        long scale = 1;
        for (int d : numbers) scale = scale / gcd(scale, d * d) * d * d;
        List<Long> values = new ArrayList<>();
        for (int d : numbers) values.add(scale / (d * d));
        // Put two extra weights on the side that benefits from pruning.
        int mid = Math.min(values.size(), (values.size() + 1) / 2 + 2);
        long remaining = 0;
        for (long value : values) remaining += value;
        long[] needs = {scale / 2};
        int size = 1;
        for (int i = 0; i < mid; ++i) {
            long value = values.get(i);
            remaining -= value;
            long[] next = new long[2 * size];
            int count = 0;
            for (int j = 0; j < size; ++j) {
                long s = needs[j];
                if (s <= remaining) next[count++] = s;
                if (s >= value) next[count++] = s - value;
            }
            needs = next;
            size = count;
        }
        Map<Long, Integer> counts = new HashMap<>();
        for (int i = 0; i < size; ++i) counts.merge(needs[i], 1, Integer::sum);
        int answer = 0;
        for (long s : subsetSums(values.subList(mid, values.size()))) {
            answer += counts.getOrDefault(s, 0);
        }
        System.out.println(answer);
    }
}
