class Solver {
    static long ten(int exponent) {
        long result = 1;
        while (exponent-- > 0)
            result *= 10;
        return result;
    }

    static String window(long x, int length) {
        String text = Long.toString(x);
        int end = text.length() + length - 1;
        while (text.length() < end)
            text += Long.toString(++x);
        return text.substring(0, end);
    }

    static long before(long bound, long period, long offset, long scale) {
        return bound / period * scale + Math.min(scale, Math.max(0L, bound % period - offset));
    }

    // Count starts in width-digit numbers strictly below stop.
    static long occurrences(String target, int width, long stop) {
        long first = ten(width - 1), total = 0;
        int length = target.length();
        if (stop == 10 * first) {
            // Only the last number has a longer successor.
            String text = window(--stop, length);
            for (int i = 0; i < width; ++i)
                if (text.startsWith(target, i))
                    ++total;
        }
        for (int tail = 0; tail + length <= width; ++tail) {
            long scale = ten(tail), period = scale * ten(length);
            long offset = Long.parseLong(target) * scale;
            total += before(stop, period, offset, scale) - before(first, period, offset, scale);
        }
        // A suffix of x matches the first j digits. The rest starts at x + 1.
        for (int j = 1; j < length && j <= width; ++j) {
            if (target.charAt(j) == '0')
                continue;
            long suffix = Long.parseLong(target.substring(0, j)), step = ten(j);
            String rest = target.substring(j);
            if (rest.length() >= width) {
                long x = Long.parseLong(rest.substring(0, width)) - 1;
                if (first <= x && x < stop && x % step == suffix &&
                    window(x, length).startsWith(target, width - j))
                    ++total;
            } else {
                long scale = ten(width - rest.length());
                long start = Long.parseLong(rest) * scale - 1;
                long low = Math.max(first, start), high = Math.min(stop, start + scale);
                long x = low + (suffix + step - low % step) % step;
                if (x < high)
                    total += 1 + (high - 1 - x) / step;
            }
        }
        return total;
    }

    static long position(long n) {
        String target = Long.toString(n);
        long rank = n, first = 1, skipped = 0;
        int width = 1;
        while (true) {
            long count = occurrences(target, width, 10 * first);
            if (rank <= count)
                break;
            rank -= count;
            skipped += 9 * first * width;
            first *= 10;
            ++width;
        }

        long low = first, high = 10 * first;
        while (low + 1 < high) {
            long mid = (low + high) / 2;
            if (occurrences(target, width, mid) < rank)
                low = mid;
            else
                high = mid;
        }
        rank -= occurrences(target, width, low);
        String text = window(low, target.length());
        for (int i = 0; i < width; ++i)
            if (text.startsWith(target, i) && --rank == 0)
                return skipped + (low - first) * width + i + 1;
        throw new IllegalStateException("No matching position");
    }

    static long solve() {
        long total = 0, n = 1;
        for (int k = 1; k <= 13; ++k) {
            n *= 3;
            total += position(n);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
