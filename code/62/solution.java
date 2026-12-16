import java.util.HashMap;
import java.util.Map;

class Solver {
    private static class Group {
        final long first;
        int count;

        Group(long first) {
            this.first = first;
        }
    }

    private static long signature(long value) {
        // Each digit has a five-bit counter, enough for any 64-bit integer.
        long key = 0;
        while (value > 0) {
            key += 1L << (5 * (value % 10));
            value /= 10;
        }
        return key;
    }

    public static void main(String[] args) {
        final int target = 5;
        long n = 1;
        for (long limit = 10; ; limit *= 10) {
            Map<Long, Group> groups = new HashMap<>();
            for (; n * n * n < limit; n++) {
                long cube = n * n * n;
                Group group = groups.computeIfAbsent(signature(cube), k -> new Group(cube));
                group.count++;
            }

            // Only a complete digit length gives the final size of each group.
            long best = limit;
            for (Group group : groups.values()) {
                if (group.count == target)
                    best = Math.min(best, group.first);
            }
            if (best < limit) {
                System.out.println(best);
                return;
            }
        }
    }
}
