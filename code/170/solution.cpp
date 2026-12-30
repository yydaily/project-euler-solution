#include <algorithm>
#include <iostream>
#include <numeric>
#include <string>

int extend(int mask, int value) {
    do {
        int bit = 1 << (value % 10);
        if (mask & bit) return -1;
        mask |= bit;
        value /= 10;
    } while (value);
    return mask;
}

bool finish(const std::string& text, int start, int factor, int mask) {
    if (start == 10) return mask == 1023;
    int product = 0;
    for (int i = start; i < 10; ++i) {
        if (i > start && text[start] == '0') break;
        product = product * 10 + (text[i] - '0');
        if (product % factor) continue;
        int updated = extend(mask, product / factor);
        if (updated >= 0 && finish(text, i + 1, factor, updated)) return true;
    }
    return false;
}

bool valid(const std::string& text) {
    int first = 0;
    for (int cut = 1; cut < 10; ++cut) {
        // The first two inputs use at most nine digits and cannot both start with 9.
        if (cut == 9 && text[0] == '9') break;
        first = first * 10 + (text[cut - 1] - '0');
        if (first % 3) continue;
        // The common factor divides every product, hence their concatenation.
        int common = std::gcd(first, std::stoi(text.substr(cut)));
        for (int d = 1; d * d <= common; ++d) {
            if (common % d) continue;
            for (int factor : {d, common / d}) {
                if (factor % 3) continue;
                int mask = extend(extend(0, factor), first / factor);
                if (mask >= 0 && finish(text, cut, factor, mask)) return true;
            }
        }
    }
    return false;
}

int main() {
    std::string text = "9876543210";
    do {
        if (valid(text)) {
            std::cout << text << '\n';
            return 0;
        }
    } while (std::prev_permutation(text.begin(), text.end()) && text[0] != '0');
}
