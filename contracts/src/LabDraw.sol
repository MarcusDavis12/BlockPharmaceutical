// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {BondVault} from "./BondVault.sol";
import {MemberRegistry} from "./MemberRegistry.sol";

/// @title Random choice of an independent lab
/// @notice A draw is requested in one block and settled with the hash of a later
/// one, so nobody asking for it knows the outcome. That block's proposer may still
/// have some influence.
library LabDraw {
    error DrawNotReady(uint256 drawBlock);

    /// @return the block whose hash will decide. It can be read from the block after it.
    function request() internal view returns (uint64) {
        return uint64(block.number) + 1;
    }

    /// @return the deciding hash, or 0 if it is too old to read (256 blocks)
    function outcome(uint64 drawBlock) internal view returns (bytes32) {
        if (block.number <= drawBlock) revert DrawNotReady(drawBlock);
        return blockhash(drawBlock);
    }

    function eligible(MemberRegistry registry, BondVault vault, uint32 lab) internal view returns (bool) {
        return lab != 0 && registry.isActive(lab) && vault.isBonded(lab);
    }

    /// @notice An active, bonded lab, each equally likely given `seed`.
    /// @param barredA never chosen (0 for none)
    /// @param barredB never chosen (0 for none)
    /// @param last chosen only if it is the sole lab left (0 for none)
    /// @return 0 if there is no such lab
    /// @dev Always scans every lab, so the gas used does not depend on the seed and
    /// a wallet's estimate stays valid in a later block.
    function pick(
        MemberRegistry registry,
        BondVault vault,
        uint256 seed,
        uint32 barredA,
        uint32 barredB,
        uint32 last
    ) internal view returns (uint32) {
        uint32[] memory labs = registry.labs();
        uint256 count;
        bool lastEligible;
        for (uint256 i = 0; i < labs.length; ++i) {
            uint32 id = labs[i];
            if (!eligible(registry, vault, id) || id == barredA || id == barredB) continue;
            if (id == last) lastEligible = true;
            else labs[count++] = id; // never ahead of the read position
        }
        if (count > 0) return labs[seed % count];
        return lastEligible ? last : 0;
    }
}
