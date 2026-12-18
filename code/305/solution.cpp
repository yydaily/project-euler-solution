#include <iostream>
#include <algorithm>
#include <stdexcept>
#include <string>

using namespace std;
using i64 = long long;

i64 ten(int exponent) {
    i64 result = 1;
    while (exponent-- > 0)
        result *= 10;
    return result;
}

string window(i64 x, int length) {
    string text = to_string(x);
    int end = (int) text.size() + length - 1;
    while ((int) text.size() < end)
        text += to_string(++x);
    return text.substr(0, end);
}

i64 before(i64 bound, i64 period, i64 offset, i64 scale) {
    return bound / period * scale + min(scale, max(0LL, bound % period - offset));
}

// Count starts in width-digit numbers strictly below stop.
i64 occurrences(const string& target, int width, i64 stop) {
    i64 first = ten(width - 1), total = 0;
    int length = target.size();
    if (stop == 10 * first) {
        // Only the last number has a longer successor.
        string text = window(--stop, length);
        for (int i = 0; i < width; ++i)
            if (text.compare(i, length, target) == 0)
                ++total;
    }
    for (int tail = 0; tail + length <= width; ++tail) {
        i64 scale = ten(tail), period = scale * ten(length);
        i64 offset = stoll(target) * scale;
        total += before(stop, period, offset, scale) - before(first, period, offset, scale);
    }
    // A suffix of x matches the first j digits. The rest starts at x + 1.
    for (int j = 1; j < length && j <= width; ++j) {
        if (target[j] == '0')
            continue;
        i64 suffix = stoll(target.substr(0, j)), step = ten(j);
        string rest = target.substr(j);
        if ((int) rest.size() >= width) {
            i64 x = stoll(rest.substr(0, width)) - 1;
            if (first <= x && x < stop && x % step == suffix &&
                window(x, length).compare(width - j, length, target) == 0)
                ++total;
        } else {
            i64 scale = ten(width - (int) rest.size());
            i64 start = stoll(rest) * scale - 1;
            i64 low = max(first, start), high = min(stop, start + scale);
            i64 x = low + (suffix + step - low % step) % step;
            if (x < high)
                total += 1 + (high - 1 - x) / step;
        }
    }
    return total;
}

i64 position(i64 n) {
    string target = to_string(n);
    i64 rank = n, first = 1, skipped = 0;
    int width = 1;
    while (true) {
        i64 count = occurrences(target, width, 10 * first);
        if (rank <= count)
            break;
        rank -= count;
        skipped += 9 * first * width;
        first *= 10;
        ++width;
    }

    i64 low = first, high = 10 * first;
    while (low + 1 < high) {
        i64 mid = (low + high) / 2;
        if (occurrences(target, width, mid) < rank)
            low = mid;
        else
            high = mid;
    }
    rank -= occurrences(target, width, low);
    string text = window(low, target.size());
    for (int i = 0; i < width; ++i)
        if (text.compare(i, target.size(), target) == 0 && --rank == 0)
            return skipped + (low - first) * width + i + 1;
    throw logic_error("No matching position");
}

i64 solve() {
    i64 total = 0, n = 1;
    for (int k = 1; k <= 13; ++k) {
        n *= 3;
        total += position(n);
    }
    return total;
}

int main() {
    cout << solve() << '\n';
}
