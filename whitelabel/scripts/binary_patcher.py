#!/usr/bin/env python3

"""
HiTechCloud vCWAF - Binary Patcher
This script patches branding strings in binary files.
Only replaces strings where new string length <= old string length.
"""

import os
import sys
import shutil
import argparse
from pathlib import Path
from typing import Dict, List, Tuple, Optional

class BinaryPatcher:
    """Binary file patcher for branding strings."""
    
    def __init__(self, binary_path: str, backup: bool = True):
        self.binary_path = Path(binary_path)
        self.backup = backup
        self.binary_data = None
        self.modifications = []
        self.skipped = []
        
        if not self.binary_path.exists():
            raise FileNotFoundError(f"Binary file not found: {binary_path}")
    
    def load(self) -> 'BinaryPatcher':
        """Load binary file into memory."""
        with open(self.binary_path, 'rb') as f:
            self.binary_data = bytearray(f.read())
        return self
    
    def find_string(self, search: str, encoding: str = 'utf-8') -> List[int]:
        """Find all occurrences of a string in binary."""
        search_bytes = search.encode(encoding)
        positions = []
        start = 0
        
        while True:
            pos = self.binary_data.find(search_bytes, start)
            if pos == -1:
                break
            positions.append(pos)
            start = pos + 1
        
        return positions
    
    def replace_string(self, old: str, new: str, encoding: str = 'utf-8') -> int:
        """Replace all occurrences of old string with new string.
        Only works when len(new) <= len(old). Pads with null bytes."""
        old_bytes = old.encode(encoding)
        new_bytes = new.encode(encoding)
        
        if len(new_bytes) > len(old_bytes):
            # Skip - can't make string longer in binary
            self.skipped.append((old, new, 'too_long'))
            return 0
        
        # Pad new string with null bytes to match old string length
        padded_new = new_bytes + b'\x00' * (len(old_bytes) - len(new_bytes))
        
        # Find and replace all occurrences
        count = 0
        start = 0
        
        while True:
            pos = self.binary_data.find(old_bytes, start)
            if pos == -1:
                break
            
            # Replace the bytes
            self.binary_data[pos:pos + len(old_bytes)] = padded_new
            count += 1
            start = pos + len(old_bytes)
        
        if count > 0:
            self.modifications.append((old, new, count))
        
        return count
    
    def save(self, output_path: Optional[str] = None) -> Path:
        """Save patched binary to file."""
        if self.backup:
            backup_path = self.binary_path.with_suffix('.backup')
            shutil.copy2(self.binary_path, backup_path)
        
        save_path = Path(output_path) if output_path else self.binary_path
        
        with open(save_path, 'wb') as f:
            f.write(self.binary_data)
        
        return save_path
    
    def get_modifications(self) -> List[Tuple[str, str, int]]:
        """Get list of modifications made."""
        return self.modifications
    
    def get_skipped(self) -> List[Tuple[str, str, str]]:
        """Get list of skipped replacements."""
        return self.skipped
    
    def verify(self) -> Dict[str, int]:
        """Verify that no old strings remain."""
        remaining = {}
        
        for old, new, count in self.modifications:
            old_bytes = old.encode('utf-8')
            remaining_count = self.binary_data.count(old_bytes)
            if remaining_count > 0:
                remaining[old] = remaining_count
        
        return remaining


def patch_binary(binary_path: str, replacements: Dict[str, str], output_path: Optional[str] = None) -> bool:
    """Patch a binary file with replacements."""
    try:
        # Create patcher
        patcher = BinaryPatcher(binary_path)
        patcher.load()
        
        # Apply replacements
        total_replacements = 0
        for old, new in replacements.items():
            count = patcher.replace_string(old, new)
            if count > 0:
                total_replacements += count
        
        if total_replacements == 0:
            return False
        
        # Save patched binary
        patcher.save(output_path)
        
        return True
        
    except Exception as e:
        print(f"Error patching {binary_path}: {e}")
        return False


def main():
    """Main function."""
    parser = argparse.ArgumentParser(description='HiTechCloud vCWAF Binary Patcher')
    parser.add_argument('binary', help='Path to binary file')
    parser.add_argument('-o', '--output', help='Output path for patched binary')
    parser.add_argument('-r', '--replace', nargs=2, action='append', 
                       metavar=('OLD', 'NEW'), help='Replace OLD with NEW')
    parser.add_argument('-f', '--file', help='Replacements file (JSON)')
    parser.add_argument('--no-backup', action='store_true', help='Do not create backup')
    
    args = parser.parse_args()
    
    # Load replacements
    replacements = {}
    
    if args.replace:
        for old, new in args.replace:
            replacements[old] = new
    
    if args.file:
        import json
        with open(args.file, 'r') as f:
            replacements.update(json.load(f))
    
    if not replacements:
        print("No replacements specified")
        sys.exit(1)
    
    # Patch binary
    success = patch_binary(args.binary, replacements, args.output)
    
    sys.exit(0 if success else 1)


if __name__ == '__main__':
    main()
