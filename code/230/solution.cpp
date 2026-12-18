#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

const std::string A = "1415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679";
const std::string B = "8214808651328230664709384460955058223172535940812848111745028410270193852110555964462294895493038196";

char digit(long long position, const std::vector<long long>& lengths) {
    auto term = std::lower_bound(lengths.begin(), lengths.end(), position) - lengths.begin();
    while (term >= 2) {
        // Positions are one-based, including the last digit of the left word.
        long long left = lengths[term - 2];
        if (position <= left) {
            term -= 2;
        } else {
            position -= left;
            --term;
        }
    }
    return (term == 0 ? A : B)[position - 1];
}

int main() {
    std::vector<long long> positions;
    long long power = 1;
    for (int n = 0; n < 18; ++n) {
        positions.push_back((127 + 19 * n) * power);
        power *= 7;
    }
    std::vector<long long> lengths = {static_cast<long long>(A.size()), static_cast<long long>(B.size())};
    while (lengths.back() < positions.back()) {
        lengths.push_back(lengths[lengths.size() - 2] + lengths.back());
    }
    for (auto it = positions.rbegin(); it != positions.rend(); ++it) {
        std::cout << digit(*it, lengths);
    }
    std::cout << '\n';
}
